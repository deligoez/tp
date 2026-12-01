package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/deligoez/tp/internal/model"
)

// liveAfterGraph has feature f, buildable on its own, going live only after
// text t; base b is a plain dependency of f.
func liveAfterGraph(live ...model.EpicLiveEdge) *model.EpicGraph {
	f := dependsOn("f", "A", "b")
	f.LiveAfter = live
	return &model.EpicGraph{
		Version:    1,
		Milestones: [][]string{{"A"}},
		Epics:      []model.Epic{dependsOn("b", "A"), f, dependsOn("t", "A")},
	}
}

// A well-formed live_after edge draws no finding.
func TestLintEpicGraph_LiveAfterCleanEdge(t *testing.T) {
	findings := LintEpicGraph(liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"}), nil)
	for _, rule := range []string{EpicRuleDanglingReference, EpicRuleMissingWhy, EpicRuleLiveAfterShape} {
		assert.Empty(t, findingsOf(t, findings, rule), rule)
	}
}

// A target no epic carries is dangling, and a blank why is missing.
func TestLintEpicGraph_LiveAfterDanglingAndMissingWhy(t *testing.T) {
	findings := LintEpicGraph(liveAfterGraph(model.EpicLiveEdge{ID: "nope", Why: " "}), nil)
	dangling := findingsOf(t, findings, EpicRuleDanglingReference)
	require.Len(t, dangling, 1)
	assert.Equal(t, []string{"f", "nope"}, dangling[0].Epics)
	assert.Contains(t, dangling[0].Message, `goes live after "nope"`)
	require.Len(t, findingsOf(t, findings, EpicRuleMissingWhy), 1)
}

// A gate member that goes live after an epic of a milestone opening after
// its own gate can never release: the gate waits on the target, the target's
// milestone on the gate. A target in the same or an earlier milestone, or a
// holder outside the gate, is not reported.
func TestLintEpicGraph_LiveAfterOpensLater(t *testing.T) {
	g := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"})
	g.Milestones = [][]string{{"A", "B"}}
	g.Epics[2].Milestone = "B"
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f"}}}
	found := findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater)
	require.Len(t, found, 1, "%v", found)
	assert.Equal(t, []string{"f", "t"}, found[0].Epics)
	assert.Contains(t, found[0].Message, `"B"`)

	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"b"}}}
	assert.Empty(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater), "f holds no gate")

	g.Epics[2].Milestone = "A"
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f"}}}
	assert.Empty(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater), "same milestone")
}

// The epic itself, a depends_on target and a repeated target are each a
// live-after-shape error.
func TestLintEpicGraph_LiveAfterShape(t *testing.T) {
	findings := findingsOf(t, LintEpicGraph(liveAfterGraph(
		model.EpicLiveEdge{ID: "f", Why: "itself"},
		model.EpicLiveEdge{ID: "b", Why: "already a dependency"},
		model.EpicLiveEdge{ID: "t", Why: "once"},
		model.EpicLiveEdge{ID: "t", Why: "twice"},
	), nil), EpicRuleLiveAfterShape)
	require.Len(t, findings, 3, "%v", findings)
	assert.Contains(t, findings[0].Message, "itself")
	assert.Contains(t, findings[1].Message, `already depends on "b"`)
	assert.Contains(t, findings[2].Message, `names "t" twice`)
	for _, f := range findings {
		assert.Equal(t, EpicSeverityError, f.Severity)
	}
}

// A live_after target of a gate member holds that gate, so it is never moot
// even when the only plain edges to it come from moot epics.
func TestMootEpics_ALiveAfterTargetOfAGateMemberIsNotMoot(t *testing.T) {
	g := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"})
	y := dependsOn("y", "A", "t")
	z := dependsOn("z", "A")
	z.Done = &model.EpicDone{At: time.Now(), Evidence: "done"}
	x := dependsOn("x", "A")
	x.DependsOn = []model.EpicDep{{AnyOf: []string{"y", "z"}, Why: "either"}}
	g.Epics = append(g.Epics, y, z, x)
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f", "x"}}}
	states, err := DeriveEpicStates(g, nil)
	require.NoError(t, err)
	moot := MootEpics(g, states)
	assert.True(t, moot["y"], "y lost its group")
	assert.False(t, moot["t"], "t holds f's release")
}

// A deferrable epic a gate member goes live after is required all the same:
// the member stays red until it is done, so the deferral changes nothing.
func TestLintEpicGraph_DeferrableLiveAfterTargetIsRequired(t *testing.T) {
	g := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"})
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f"}, Deferrable: []string{"t"}}}
	found := findingsOf(t, LintEpicGraph(g, nil), EpicRuleDeferrableRequired)
	require.Len(t, found, 1, "%v", found)
	assert.ElementsMatch(t, []string{"t", "f"}, found[0].Epics)
	assert.Contains(t, found[0].Message, "goes live after it")
}

// A gate's scope pulls in what its members go live after, a done member's
// too, since the gate stays red until the target is done; the fingerprint
// moves with the edge.
func TestMilestoneScope_TakesAMembersLiveAfterTarget(t *testing.T) {
	g := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"})
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f"}}}
	g.Epics[1].Done = &model.EpicDone{At: time.Now(), Evidence: "built"}
	states, err := DeriveEpicStates(g, nil)
	require.NoError(t, err)
	var ids []string
	for _, m := range MilestoneScope(g, states, nil, "A").Closure {
		for _, e := range m.Epics {
			ids = append(ids, e.ID)
		}
	}
	assert.Contains(t, ids, "t")

	with := gateScopeFingerprint(g, "A", epicsByID(g))
	g.Epics[1].LiveAfter = nil
	assert.NotEqual(t, with, gateScopeFingerprint(g, "A", epicsByID(g)))
}

// A condition whose one direct dependency is done and held by one target is
// not actionable, reason live_held; once the target is done it is.
func TestConditionsNotActionable_LiveHeldDependency(t *testing.T) {
	g := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"})
	g.Epics[1].Done = &model.EpicDone{At: time.Now(), Evidence: "built"}
	c := dependsOn("go", "A", "f")
	c.Condition, c.Acceptance = true, "switched on"
	g.Epics = append(g.Epics, c)
	reasons := func() []string {
		states, err := DeriveEpicStates(g, nil)
		require.NoError(t, err)
		return ConditionsNotActionable(g, states, MilestoneGates(g, states), nil)["go"]
	}
	assert.Contains(t, reasons(), NotActionableLiveHeld)
	g.Epics[2].Done = &model.EpicDone{At: time.Now(), Evidence: "signed"}
	assert.NotContains(t, reasons(), NotActionableLiveHeld)
}

// The opens-later check reads a gate member at any place in the graph, the
// first included.
func TestLintEpicGraph_LiveAfterOpensLaterFirstEpic(t *testing.T) {
	g := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"})
	g.Epics[0], g.Epics[1] = g.Epics[1], g.Epics[0]
	g.Milestones = [][]string{{"A", "B"}}
	g.Epics[2].Milestone = "B"
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f"}}}
	require.Len(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater), 1)
}

// liveHoldsOnGraph is liveAfterGraph on track [A, B] with t moved to B and a
// release condition rel in A that A's gate hands its live holds to.
func liveHoldsOnGraph() *model.EpicGraph {
	g := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"})
	g.Milestones = [][]string{{"A", "B"}}
	g.Epics[2].Milestone = "B"
	rel := dependsOn("rel", "A")
	rel.Condition, rel.Acceptance = true, "the operator releases"
	g.Epics = append(g.Epics, rel)
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f"}, LiveHoldsOn: "rel"}}
	return g
}

// A gate that hands its live holds to a condition does not wait on them, so a
// target opening after it is no deadlock; once that condition is itself a
// member of the gate it is again, and so is a gate member condition whose
// direct dependency goes live after a later milestone.
func TestLintEpicGraph_LiveAfterOpensLaterThroughACondition(t *testing.T) {
	g := liveHoldsOnGraph()
	assert.Empty(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater), "the gate does not wait")

	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f", "rel"}, LiveHoldsOn: "rel"}}
	found := findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater)
	require.Len(t, found, 1, "%v", found)
	assert.Contains(t, found[0].Message, `whose hold the gate member "rel" of milestone "A" carries`)

	g = liveHoldsOnGraph()
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"rel"}}}
	g.Epics[3].DependsOn = []model.EpicDep{{ID: "f", Why: "rel switches f on"}}
	require.Len(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater), 1, "a dependency's hold reaches the gate through rel")
}

// The gate's scope leaves out what its members go live after once it hands
// the holds to a condition, and takes them again through that condition when
// the condition is in the closure.
func TestMilestoneScope_LiveHoldsOn(t *testing.T) {
	g := liveHoldsOnGraph()
	g.Epics[2].Milestone = "A"
	closure := func() []string {
		states, err := DeriveEpicStates(g, nil)
		require.NoError(t, err)
		var ids []string
		for _, m := range MilestoneScope(g, states, nil, "A").Closure {
			for _, e := range m.Epics {
				ids = append(ids, e.ID)
			}
		}
		return ids
	}
	assert.NotContains(t, closure(), "t")
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f", "rel"}, LiveHoldsOn: "rel"}}
	assert.Contains(t, closure(), "t")
}

// A live_after nothing enforces (no gate that holds it, no condition that
// carries it) is a warning: the hold would be read nowhere.
func TestLintEpicGraph_LiveAfterUnenforced(t *testing.T) {
	g := liveHoldsOnGraph()
	assert.Empty(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterUnenforced), "rel carries it")
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"b"}}}
	found := findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterUnenforced)
	require.Len(t, found, 1, "%v", found)
	assert.Equal(t, EpicSeverityWarning, found[0].Severity)
	assert.Equal(t, []string{"f"}, found[0].Epics)
}

// A gate that hands its live holds to a condition does not need its members'
// targets, so deferring one is no deferrable-required finding.
func TestLintEpicGraph_DeferrableLiveAfterTargetUnderLiveHoldsOn(t *testing.T) {
	g := liveHoldsOnGraph()
	g.Epics[2].Milestone = "A"
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f"}, Deferrable: []string{"t"}, LiveHoldsOn: "rel"}}
	assert.Empty(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleDeferrableRequired))
}

// A live_after target is never moot, whoever carries the hold.
func TestMootEpics_ALiveAfterTargetIsNeverMoot(t *testing.T) {
	g := liveHoldsOnGraph()
	g.Epics[2].Milestone = "A"
	y := dependsOn("y", "A", "t")
	z := dependsOn("z", "A")
	z.Done = &model.EpicDone{At: time.Now(), Evidence: "done"}
	x := dependsOn("x", "A")
	x.DependsOn = []model.EpicDep{{AnyOf: []string{"y", "z"}, Why: "either"}}
	g.Epics = append(g.Epics, y, z, x)
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f", "x"}, LiveHoldsOn: "rel"}}
	states, err := DeriveEpicStates(g, nil)
	require.NoError(t, err)
	moot := MootEpics(g, states)
	assert.True(t, moot["y"])
	assert.False(t, moot["t"])
}

// The markdown export lists what an epic goes live after in its depends-on
// cell, after the edges and marked apart.
func TestEpicGraphMarkdown_LiveAfter(t *testing.T) {
	md := EpicGraphMarkdown(liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"}))
	assert.Contains(t, md, "; live after t: f goes live with t's text |")
}

// An epic's review block shows its live_after list after depends_on, and the
// snapshot parser keeps the two lists apart, a live_after entry keyed
// "live after <id>", so neither why absorbs the other section.
func TestEpicBlock_LiveAfter(t *testing.T) {
	e := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"}).Epics[1]
	e.DependsOn[0].Why = "f builds on b"
	block := epicBlock(&e)
	assert.Contains(t, block, "live_after:\n- t: f goes live with t's text\n")
	p := parseEpicBlock(block)
	assert.Equal(t, "f builds on b", p.edges["b"])
	assert.Equal(t, "f goes live with t's text", p.edges["live after t"])
}

// A gate waits on the holds a condition carries when a member depends on that
// condition, however far down: the member cannot be done before it.
func TestLintEpicGraph_LiveAfterOpensLaterThroughADependedCondition(t *testing.T) {
	g := liveHoldsOnGraph()
	n := dependsOn("n", "A", "rel")
	g.Epics = append(g.Epics, n)
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f", "n"}, LiveHoldsOn: "rel"}}
	found := findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater)
	require.Len(t, found, 1, "%v", found)
	assert.Contains(t, found[0].Message, `condition "rel" carries, which gate member "n"`)

	g.Epics[4].DependsOn = []model.EpicDep{{AnyOf: []string{"rel", "b"}, Why: "either"}}
	assert.Empty(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater), "another member can satisfy the group")

	g.Epics[4].DependsOn = []model.EpicDep{{ID: "rel", Why: "w"}}
	g.Epics[3].Done = &model.EpicDone{At: time.Now(), Evidence: "released"}
	assert.Empty(t, findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterOpensLater), "a done condition holds nothing")
}

// live_holds_on must name a condition: an absent epic and a work epic are
// each a live-holds-on error naming the milestone.
func TestLintEpicGraph_LiveHoldsOnNamesACondition(t *testing.T) {
	for value, want := range map[string]string{"nope": "which names no epic", "f": "which is no condition"} {
		g := liveHoldsOnGraph()
		g.Gates["A"] = model.EpicGate{Members: []string{"f"}, LiveHoldsOn: value}
		found := findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveHoldsOn)
		require.Len(t, found, 1, value)
		assert.Contains(t, found[0].Message, want, value)
		assert.Equal(t, []string{"A"}, found[0].Names, value)
	}
	assert.Empty(t, findingsOf(t, LintEpicGraph(liveHoldsOnGraph(), nil), EpicRuleLiveHoldsOn))
}

// A condition already done enforces nothing it carries, so its holders are
// unenforced.
func TestLintEpicGraph_LiveAfterUnenforcedByADoneCondition(t *testing.T) {
	g := liveHoldsOnGraph()
	g.Epics[3].Done = &model.EpicDone{At: time.Now(), Evidence: "released"}
	found := findingsOf(t, LintEpicGraph(g, nil), EpicRuleLiveAfterUnenforced)
	require.Len(t, found, 1, "%v", found)
	assert.Equal(t, []string{"f"}, found[0].Epics)
}

// The condition's done refusal names the gate that hands it the hold.
func TestRecordEpicDone_NamesTheGateThatHandsTheHold(t *testing.T) {
	g := liveHoldsOnGraph()
	g.Epics[1].Done = &model.EpicDone{At: time.Now(), Evidence: "built"}
	g.Epics[0].Done = &model.EpicDone{At: time.Now(), Evidence: "built"}
	err := RecordEpicDone("rel", "release", t.TempDir(), time.Now())(g)
	var refused *EpicDoneRefusedError
	require.ErrorAs(t, err, &refused)
	assert.True(t, refused.LiveHeld)
	assert.Contains(t, refused.Error(), `gate "A" hands it`)
	assert.Contains(t, refused.Error(), `"f" goes live after "t"`)
}
