package dashboard_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A condition waits on the live holds of its direct dependencies and of the
// effective members of every gate naming it in live_holds_on (deferrable ones
// left out, implicit members read from the milestone); only those still held
// are listed, in dependency then gate order, each with what it waits on.
func TestPure_ConditionLiveHeldListsWhatTheConditionWaitsOn(t *testing.T) {
	t.Parallel()
	got := runPure(t, `const graph = {
  milestones: [["A", "B"]],
  gates: { A: { members: ["f", "d"], deferrable: ["d"], live_holds_on: "rel" }, B: { live_holds_on: "rel" } },
  epics: [{ id: "rel", condition: true, depends_on: [{ id: "x" }, { any_of: ["y", "z"] }] }],
};
const epics = [
  { id: "rel", milestone: "A", condition: true, live_held_by: [] },
  { id: "x", milestone: "A", live_held_by: ["t1"] },
  { id: "y", milestone: "A", live_held_by: [] },
  { id: "z", milestone: "A", live_held_by: ["t2"] },
  { id: "f", milestone: "A", live_held_by: ["t3", "t4"] },
  { id: "d", milestone: "A", live_held_by: ["t5"] },
  { id: "g", milestone: "B", live_held_by: ["t6"] },
  { id: "c", milestone: "B", condition: true, live_held_by: ["t7"] },
  { id: "h", milestone: "B", live_held_by: [] },
];
out([P.conditionLiveHeld(graph, epics, "rel"), P.conditionLiveHeld(graph, epics, "nope")]);`)
	assert.JSONEq(t, `[[
  {"id": "x", "by": ["t1"]},
  {"id": "z", "by": ["t2"]},
  {"id": "f", "by": ["t3", "t4"]},
  {"id": "g", "by": ["t6"]}
], []]`, got)
}

// A milestone whose gate hands its live holds to a condition says so in its
// detail; one that holds them itself shows no such line.
func TestPure_MilestoneDetailNamesTheConditionCarryingItsHolds(t *testing.T) {
	t.Parallel()
	got := runPure(t, `const t = (k, v) => k + ":" + ((v && v.id) || "");
const m = { milestone: "A", open: true, state: { members: 1, members_done: 1 } };
const dc = { described: 0, all: 1 };
out([P.milestoneHTML(m, { live_holds_on: "rel<" }, dc, {}, t), P.milestoneHTML(m, {}, dc, {}, t)]);`)
	assert.Contains(t, got, `ms.liveHoldsOn:rel&lt;`)
	assert.Equal(t, 1, strings.Count(got, "ms.field.liveHolds"), "only the gate naming a condition")
}

// The condition's drawer lists what still waits to go live, each holder with
// the targets it waits on, under its own heading, only when there are any.
func TestPage_ConditionDrawerListsWhatWaitsToGoLive(t *testing.T) {
	t.Parallel()
	_, script := pageText(t)
	for _, s := range []string{
		`const liveHeld = e.condition ? tpPure.conditionLiveHeld(g.graph || {}, g.epics || [], id) : [];`,
		`(liveHeld.length ? "<div><h4>" + esc(t("drawer.waitsLive")) + "</h4>" + rows("waitslive", liveHeld.map((h) => "<li>" + epicLink(h.id) + ' <span class="muted">' + esc(t("drawer.waitsLiveOn")) + "</span> " + h.by.map(epicLink).join(", ") + "</li>")) + "</div>" : "") +`,
	} {
		assert.Contains(t, script, s)
	}
}
