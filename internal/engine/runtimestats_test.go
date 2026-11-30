package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/deligoez/tp/internal/model"
)

var statsT0 = time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)

// statsRow is a finished attempt of kind starting at offset seconds past
// statsT0 and lasting dur seconds; dur < 0 is an attempt still running.
func statsRow(seq int, kind UnitKind, id string, offset, dur float64) RunUnitRow {
	row := RunUnitRow{Seq: seq, Kind: kind, ID: id, Attempt: 1,
		StartedAt: statsT0.Add(time.Duration(offset * float64(time.Second))).Format(time.RFC3339Nano)}
	if dur >= 0 {
		code := 0
		row.ExitCode, row.DurationSeconds = &code, &dur
	}
	return row
}

// The run's rows give unit time per kind (finished attempts only), each
// phase's wall-clock span, and the duration of each round this run drove from
// its first role unit to its record unit.
func TestRunTimeStats_KindsPhasesAndRounds(t *testing.T) {
	st := &RunState{StartedAt: statsT0.Format(time.RFC3339Nano), Totals: RunTotals{WallClockSeconds: 700}, Units: []RunUnitRow{
		statsRow(1, UnitImplement, "a", 0, 100),
		statsRow(2, UnitImplement, "b", 10, 200),
		statsRow(3, UnitImplement, "a", 120, 50),
		statsRow(4, UnitAuditRole, "spec-coverage", 300, 60),
		statsRow(5, UnitAuditRole, "security", 300, 90),
		statsRow(6, UnitAuditRecord, "1", 400, 20),
		statsRow(7, UnitAuditFix, "x", 420, 30),
		statsRow(8, UnitAuditRole, "spec-coverage", 500, -1),
	}}

	got := RunTimeStats(st, statsT0.Add(600*time.Second), true)

	assert.Equal(t, []KindTime{
		{Kind: UnitImplement, Units: 3, Seconds: 350},
		{Kind: UnitAuditRole, Units: 2, Seconds: 150},
		{Kind: UnitAuditRecord, Units: 1, Seconds: 20},
		{Kind: UnitAuditFix, Units: 1, Seconds: 30},
	}, got.ByKind)

	require.Len(t, got.Phases, 2)
	assert.Equal(t, PhaseImplement, got.Phases[0].Phase)
	assert.InDelta(t, 210, got.Phases[0].Seconds, 0.001, "first start to the latest end")
	require.NotNil(t, got.Phases[0].EndedAt)
	assert.Equal(t, PhaseAudit, got.Phases[1].Phase)
	assert.Nil(t, got.Phases[1].EndedAt, "a unit of it still runs")
	assert.InDelta(t, 300, got.Phases[1].Seconds, 0.001, "to now while it runs")

	assert.Equal(t, []RoundTime{{Loop: PhaseAudit, Round: 1, Seconds: 120}}, got.Rounds)
	assert.Nil(t, got.GateSeconds, "no gate ran under a cap")
	assert.Nil(t, got.GateWaitSeconds)
	require.NotNil(t, got.SecondsPerUnit)
	assert.InDelta(t, 100, *got.SecondsPerUnit, 0.001, "700 s over 7 finished attempts")
}

// Gate time and waits sum the rows and the main-branch gates.
func TestRunTimeStats_GatesSumRowsAndMainGates(t *testing.T) {
	row := statsRow(1, UnitImplement, "a", 0, 100)
	gate, wait := 30.0, 5.0
	row.GateSeconds, row.WaitSeconds = &gate, &wait
	st := &RunState{Units: []RunUnitRow{row}, MainGates: []RunMainGateRow{{ID: "a", WaitSeconds: 3, GateSeconds: 20}}}

	got := RunTimeStats(st, statsT0.Add(time.Hour), true)
	require.NotNil(t, got.GateSeconds)
	require.NotNil(t, got.GateWaitSeconds)
	assert.InDelta(t, 50, *got.GateSeconds, 0.001)
	assert.InDelta(t, 8, *got.GateWaitSeconds, 0.001)
}

// A task audit that runs in the audit phase belongs to the audit phase: it
// does not stretch the implement span over the audit.
func TestRunTimeStats_ATaskAuditJoinsThePhaseItRunsIn(t *testing.T) {
	st := &RunState{Units: []RunUnitRow{
		statsRow(1, UnitImplement, "a", 0, 100),
		statsRow(2, UnitAuditRole, "security", 200, 50),
		statsRow(3, UnitTaskAuditRole, "a", 260, 10),
		statsRow(4, UnitAuditRecord, "1", 300, 10),
	}}
	got := RunTimeStats(st, statsT0.Add(time.Hour), true)
	require.Len(t, got.Phases, 2)
	assert.InDelta(t, 100, got.Phases[0].Seconds, 0.001, "implement ends with its last unit")
	assert.InDelta(t, 110, got.Phases[1].Seconds, 0.001)
}

// A record attempt that fails does not end its round: the retry that
// succeeds does, and the round runs from its first role unit to that retry.
func TestRunTimeStats_AFailedRecordDoesNotEndTheRound(t *testing.T) {
	failed := statsRow(2, UnitAuditRecord, "1", 100, 10)
	one := 1
	failed.ExitCode = &one
	st := &RunState{Units: []RunUnitRow{
		statsRow(1, UnitAuditRole, "security", 0, 100),
		failed,
		statsRow(3, UnitAuditRecord, "1", 120, 10),
	}}
	got := RunTimeStats(st, statsT0.Add(time.Hour), true)
	assert.Equal(t, []RoundTime{{Loop: PhaseAudit, Round: 1, Seconds: 130}}, got.Rounds)
}

// A run that is not live has no phase still going: an attempt it left
// unfinished ends nothing, and the phase closes at its last known end.
func TestRunTimeStats_ADeadRunHasNoOngoingPhase(t *testing.T) {
	st := &RunState{Units: []RunUnitRow{
		statsRow(1, UnitImplement, "a", 0, 100),
		statsRow(2, UnitImplement, "b", 50, -1),
	}}
	got := RunTimeStats(st, statsT0.Add(time.Hour), false)
	require.Len(t, got.Phases, 1)
	require.NotNil(t, got.Phases[0].EndedAt, "nothing runs in a dead run")
	assert.InDelta(t, 100, got.Phases[0].Seconds, 0.001)

	live := RunTimeStats(st, statsT0.Add(time.Hour), true)
	assert.Nil(t, live.Phases[0].EndedAt, "a live run's unfinished attempt is still going")
}

// measuredTask is a done task estimated at est minutes that took took minutes.
func measuredTask(est int, took float64) *model.Task {
	start := statsT0
	end := start.Add(time.Duration(took * float64(time.Minute)))
	return &model.Task{Status: model.StatusDone, EstimateMinutes: est, StartedAt: &start, ClosedAt: &end}
}

// The calibration is the median actual-to-estimate ratio over measured done
// tasks, and needs five of them; implicit durations and unestimated tasks are
// not measured.
func TestEstimateRatio_MedianOverMeasuredTasks(t *testing.T) {
	implicit := measuredTask(10, 100)
	implicit.DurationSource = model.DurationSourceImplicit
	open := measuredTask(10, 100)
	open.Status = model.StatusOpen
	tasks := []*model.Task{
		measuredTask(10, 20), measuredTask(10, 20), measuredTask(10, 10),
		measuredTask(10, 30), implicit, measuredTask(0, 50), open,
	}
	_, sample, ok := EstimateRatio(tasks)
	assert.False(t, ok, "four measured tasks are too few")
	assert.Equal(t, 4, sample)

	ratio, sample, ok := EstimateRatio(append(tasks, measuredTask(20, 40)))
	require.True(t, ok)
	assert.Equal(t, 5, sample)
	assert.InDelta(t, 2, ratio, 0.001)
}

// The median of an even sample is the mean of the two middle ratios, of an
// odd one the middle ratio; a one-minute estimate and a sub-minute task are
// measured, a task closed the instant it started is not.
func TestEstimateRatio_MedianOfOddAndEvenSamples(t *testing.T) {
	even := []*model.Task{
		measuredTask(10, 10), measuredTask(10, 20), measuredTask(10, 30),
		measuredTask(10, 50), measuredTask(10, 60), measuredTask(1, 0.5),
		measuredTask(10, 0),
	}
	ratio, sample, ok := EstimateRatio(even)
	require.True(t, ok)
	assert.Equal(t, 6, sample, "the instant task is not measured")
	assert.InDelta(t, 2.5, ratio, 0.001, "between 2 and 3")

	ratio, sample, ok = EstimateRatio(even[1:6])
	require.True(t, ok)
	assert.Equal(t, 5, sample)
	assert.InDelta(t, 3, ratio, 0.001, "the middle of 0.5, 2, 3, 5, 6")

	ratio, _, ok = EstimateRatio(even[:3])
	assert.False(t, ok)
	assert.Zero(t, ratio, "too few measured tasks carry no ratio")
}

// A run with nothing finished has no pace; a phase whose running attempt is
// followed by a finished one is still going, and a later row that started
// earlier moves the phase's start back.
func TestRunTimeStats_RunningPhasesAndEarlierStarts(t *testing.T) {
	st := &RunState{Totals: RunTotals{WallClockSeconds: 50}, Units: []RunUnitRow{
		statsRow(1, UnitImplement, "a", 100, -1),
	}}
	assert.Nil(t, RunTimeStats(st, statsT0.Add(time.Hour), true).SecondsPerUnit, "no attempt finished")

	st.Units = append(st.Units, statsRow(2, UnitImplement, "b", 50, 10))
	got := RunTimeStats(st, statsT0.Add(1000*time.Second), true)
	require.Len(t, got.Phases, 1)
	assert.Nil(t, got.Phases[0].EndedAt, "a still running")
	assert.Equal(t, statsT0.Add(50*time.Second).Format(time.RFC3339), got.Phases[0].StartedAt)
	assert.InDelta(t, 950, got.Phases[0].Seconds, 0.001)
}

// The work ahead is the estimates of the tasks not done, scaled by a ratio
// when there is one.
func TestWorkAhead_ScalesTheRemainingEstimates(t *testing.T) {
	tf := &model.TaskFile{Tasks: []model.Task{
		{ID: "a", Status: model.StatusDone, EstimateMinutes: 50},
		{ID: "b", Status: model.StatusOpen, EstimateMinutes: 10},
		{ID: "c", Status: model.StatusWIP, EstimateMinutes: 20},
	}}
	got := WorkAhead(tf, 1.5, true)
	require.NotNil(t, got)
	assert.Equal(t, 2, got.Tasks)
	assert.Equal(t, 30, got.EstimateMinutes)
	assert.InDelta(t, 45, got.Minutes, 0.001)

	raw := WorkAhead(tf, 0, false)
	assert.InDelta(t, 30, raw.Minutes, 0.001, "no ratio, the raw estimate")
	assert.Nil(t, raw.Ratio)

	tf.Tasks = tf.Tasks[:1]
	assert.Nil(t, WorkAhead(tf, 1.5, true), "nothing left, nothing ahead")
}
