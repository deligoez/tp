package engine

import (
	"slices"
	"strconv"
	"time"

	"github.com/deligoez/tp/internal/model"
)

// RunTime is a run's time, derived from its rows at read time
// (spec/backlog/run-time-stats.md). Nothing here is stored.
type RunTime struct {
	// ByKind is the summed duration of the finished attempts of each kind,
	// in the order the kinds first ran. Pooled units overlap, so it is unit
	// time, not wall-clock time.
	ByKind []KindTime `json:"by_kind"`
	// Phases is each phase's wall-clock span, in the order they began.
	Phases []PhaseSpan `json:"phases"`
	// Rounds are the rounds this run drove to a record, each from its first
	// role unit's start to its record unit's end.
	Rounds []RoundTime `json:"rounds"`
	// GateSeconds and GateWaitSeconds sum the gates that ran under a gate cap
	// and their waits for a slot; null when none was recorded.
	GateSeconds     *float64 `json:"gate_seconds"`
	GateWaitSeconds *float64 `json:"gate_wait_seconds"`
	// SecondsPerUnit is the run's wall-clock time per finished attempt; null
	// before one has finished.
	SecondsPerUnit *float64 `json:"seconds_per_unit"`
}

// KindTime is one unit kind's finished attempts and their summed duration.
type KindTime struct {
	Kind    UnitKind `json:"kind"`
	Units   int      `json:"units"`
	Seconds float64  `json:"seconds"`
}

// PhaseSpan is one phase from its first unit's start to its last unit's end;
// EndedAt is null while a unit of it runs, and Seconds then runs to now.
type PhaseSpan struct {
	Phase     string  `json:"phase"`
	StartedAt string  `json:"started_at"`
	EndedAt   *string `json:"ended_at"`
	Seconds   float64 `json:"seconds"`
}

// RoundTime is one round this run drove: its loop (review, audit or
// task-audit), its number, and its wall-clock duration.
type RoundTime struct {
	Loop    string  `json:"loop"`
	Round   int     `json:"round"`
	Seconds float64 `json:"seconds"`
}

// loopTaskAudit names the task audit's rounds in RoundTime.
const loopTaskAudit = "task-audit"

// kindPhase is the phase a unit kind runs in ("" for a task audit, which runs
// in whichever phase is current: implement, or audit for a debt it settles),
// and the loop it belongs to with whether it is that loop's record unit (""
// for a kind in no loop).
func kindPhase(k UnitKind) (phase, loop string, record bool) {
	switch k {
	case UnitReviewRole, UnitReviewResolve:
		return PhaseReview, PhaseReview, false
	case UnitReviewRecord:
		return PhaseReview, PhaseReview, true
	case UnitDecompose:
		return PhaseDecompose, "", false
	case UnitAuditRole, UnitAuditFix:
		return PhaseAudit, PhaseAudit, false
	case UnitAuditRecord:
		return PhaseAudit, PhaseAudit, true
	case UnitTaskAuditRole:
		return "", loopTaskAudit, false
	case UnitTaskAuditRecord:
		return "", loopTaskAudit, true
	default:
		return PhaseImplement, "", false
	}
}

// RunTimeStats derives st's time at now. live says the run's driver still
// holds it: an attempt a dead run left unfinished is still going nowhere, so
// only a live run's unfinished attempts keep a phase open.
func RunTimeStats(st *RunState, now time.Time, live bool) RunTime {
	out := RunTime{ByKind: []KindTime{}, Phases: []PhaseSpan{}, Rounds: []RoundTime{}}
	finished := 0
	rounds := roundTracker{start: map[string]time.Time{}, done: []RoundTime{}}
	current := PhaseImplement
	for i := range st.Units {
		row := &st.Units[i]
		start, err := time.Parse(time.RFC3339Nano, row.StartedAt)
		hasStart := err == nil
		if phase, _, _ := kindPhase(row.Kind); phase != "" {
			current = phase
		}
		if hasStart && (live || row.DurationSeconds != nil) {
			out.Phases = spanPhase(out.Phases, current, start, rowEnd(row, start))
		}
		if row.DurationSeconds == nil {
			continue
		}
		finished++
		out.ByKind = addKindTime(out.ByKind, row.Kind, *row.DurationSeconds)
		if hasStart {
			rounds.see(row, start)
		}
	}
	out.Rounds = rounds.done
	closePhases(out.Phases, now)
	out.GateSeconds, out.GateWaitSeconds = gateTotals(st)
	if finished > 0 {
		pace := float64(st.Totals.WallClockSeconds) / float64(finished)
		out.SecondsPerUnit = &pace
	}
	return out
}

// roundTracker follows each loop's round through a run's finished rows: the
// earliest role unit since the loop's last record starts a round, and the
// record unit, whose id is the round number, ends it.
type roundTracker struct {
	start map[string]time.Time
	done  []RoundTime
}

// see takes one finished row that started at start.
func (r *roundTracker) see(row *RunUnitRow, start time.Time) {
	_, loop, record := kindPhase(row.Kind)
	switch {
	case loop == "":
	case record && (row.ExitCode == nil || *row.ExitCode != 0):
		// A failed record recorded nothing; its retry ends the round.
	case record:
		if first, ok := r.start[loop]; ok {
			if n, err := strconv.Atoi(row.ID); err == nil {
				r.done = append(r.done, RoundTime{Loop: loop, Round: n, Seconds: rowEnd(row, start).Sub(first).Seconds()})
			}
		}
		delete(r.start, loop)
	case row.Kind == UnitAuditFix || row.Kind == UnitReviewResolve:
		// A disposition follows its round's record; it starts no round.
	default:
		if first, ok := r.start[loop]; !ok || start.Before(first) {
			r.start[loop] = start
		}
	}
}

// rowEnd is when a finished row ended; the zero time for one still running.
func rowEnd(row *RunUnitRow, start time.Time) time.Time {
	if row.DurationSeconds == nil {
		return time.Time{}
	}
	return start.Add(time.Duration(*row.DurationSeconds * float64(time.Second)))
}

// spanPhase widens phase's span to cover a row from start to end (the zero
// time while the row runs), adding the phase when it has not run before.
func spanPhase(spans []PhaseSpan, phase string, start, end time.Time) []PhaseSpan {
	i := slices.IndexFunc(spans, func(s PhaseSpan) bool { return s.Phase == phase })
	if i < 0 {
		spans = append(spans, PhaseSpan{Phase: phase, StartedAt: start.UTC().Format(time.RFC3339)})
		i = len(spans) - 1
	}
	s := &spans[i]
	if first, err := time.Parse(time.RFC3339, s.StartedAt); err == nil && start.Before(first) {
		s.StartedAt = start.UTC().Format(time.RFC3339)
	}
	switch {
	case end.IsZero():
		s.EndedAt = nil
		s.Seconds = -1 // running; closePhases measures it to now
	case s.Seconds >= 0:
		if s.EndedAt == nil || end.After(parseOr(*s.EndedAt)) {
			e := end.UTC().Format(time.RFC3339)
			s.EndedAt = &e
		}
	}
	return spans
}

// closePhases fills each span's seconds: to its end, or to now while it runs.
func closePhases(spans []PhaseSpan, now time.Time) {
	for i := range spans {
		s := &spans[i]
		start := parseOr(s.StartedAt)
		end := now
		if s.Seconds >= 0 && s.EndedAt != nil {
			end = parseOr(*s.EndedAt)
		} else {
			s.EndedAt = nil
		}
		s.Seconds = end.Sub(start).Seconds()
	}
}

// parseOr parses an RFC 3339 time, the zero time when it does not parse.
func parseOr(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// addKindTime adds one finished attempt of kind.
func addKindTime(kinds []KindTime, kind UnitKind, seconds float64) []KindTime {
	for i := range kinds {
		if kinds[i].Kind == kind {
			kinds[i].Units++
			kinds[i].Seconds += seconds
			return kinds
		}
	}
	return append(kinds, KindTime{Kind: kind, Units: 1, Seconds: seconds})
}

// gateTotals sums the gate time and slot waits of the rows and the main-branch
// gates; both nil when none was recorded.
func gateTotals(st *RunState) (gate, wait *float64) {
	var g, w float64
	seen := false
	for i := range st.Units {
		if s := st.Units[i].GateSeconds; s != nil {
			g, seen = g+*s, true
		}
		if s := st.Units[i].WaitSeconds; s != nil {
			w, seen = w+*s, true
		}
	}
	for _, m := range st.MainGates {
		g, w, seen = g+m.GateSeconds, w+m.WaitSeconds, true
	}
	if !seen {
		return nil, nil
	}
	return &g, &w
}

// estimateSampleMin is how many measured done tasks a calibration needs.
const estimateSampleMin = 5

// EstimateRatio is the median ratio of actual to estimated minutes over the
// measured done tasks, how many were measured, and whether there were enough
// (estimateSampleMin). A task is measured when it has an estimate, a start
// and a close that tp timed (not an implicit claim), as tp report counts it.
func EstimateRatio(tasks []*model.Task) (ratio float64, sample int, ok bool) {
	var ratios []float64
	for _, t := range tasks {
		if t.Status != model.StatusDone || t.EstimateMinutes <= 0 || t.StartedAt == nil || t.ClosedAt == nil ||
			t.DurationSource == model.DurationSourceImplicit {
			continue
		}
		actual := t.ClosedAt.Sub(*t.StartedAt).Minutes()
		if actual <= 0 {
			continue
		}
		ratios = append(ratios, actual/float64(t.EstimateMinutes))
	}
	if len(ratios) < estimateSampleMin {
		return 0, len(ratios), false
	}
	slices.Sort(ratios)
	mid := len(ratios) / 2
	if len(ratios)%2 == 1 {
		return ratios[mid], len(ratios), true
	}
	return (ratios[mid-1] + ratios[mid]) / 2, len(ratios), true
}

// Ahead is the work a task file has left: its tasks not done, their summed
// estimate, and that estimate scaled by Ratio when there is one. It is work
// time, not a finish time.
type Ahead struct {
	Tasks           int      `json:"tasks"`
	EstimateMinutes int      `json:"estimate_minutes"`
	Ratio           *float64 `json:"ratio"`
	Sample          int      `json:"sample"`
	Minutes         float64  `json:"minutes"`
}

// WorkAhead is tf's work left, scaled by ratio when calibrated; nil when every
// task is done.
func WorkAhead(tf *model.TaskFile, ratio float64, calibrated bool) *Ahead {
	a := &Ahead{}
	for i := range tf.Tasks {
		if tf.Tasks[i].Status == model.StatusDone {
			continue
		}
		a.Tasks++
		a.EstimateMinutes += tf.Tasks[i].EstimateMinutes
	}
	if a.Tasks == 0 {
		return nil
	}
	a.Minutes = float64(a.EstimateMinutes)
	if calibrated {
		r := ratio
		a.Ratio = &r
		a.Minutes *= ratio
	}
	return a
}

// ProjectWorkAhead is tf's work left, calibrated against the done tasks of
// every task file git sees in the repository holding root, tf's own done tasks
// included; nil when every task of tf is done. A task file that cannot be
// read is left out of the sample.
func ProjectWorkAhead(root string, tf *model.TaskFile) *Ahead {
	var sample []*model.Task
	for _, path := range UnchosenTaskFiles(root) {
		other, err := model.ReadTaskFile(path)
		if err != nil {
			continue
		}
		for i := range other.Tasks {
			sample = append(sample, &other.Tasks[i])
		}
	}
	ratio, n, ok := EstimateRatio(sample)
	a := WorkAhead(tf, ratio, ok)
	if a != nil {
		a.Sample = n
	}
	return a
}
