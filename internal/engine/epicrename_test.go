package engine

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/deligoez/tp/internal/model"
)

// renameGraph names epic "old" in every place a graph stores an epic id, and
// mentions it in text an operator wrote.
func renameGraph() *model.EpicGraph {
	old := dependsOn("old", "A")
	old.Title = "Old work"
	rel := dependsOn("rel", "A")
	rel.Condition, rel.Acceptance = true, "releases once old is live"
	f := dependsOn("f", "A", "old")
	f.DependsOn[0].Why = "f builds on old"
	f.DependsOn = append(f.DependsOn, model.EpicDep{AnyOf: []string{"old", "x"}, Why: "either"})
	f.LiveAfter = []model.EpicLiveEdge{{ID: "old", Why: "live with old"}}
	f.Tags = []string{"checked"}
	return &model.EpicGraph{
		Version:    1,
		Milestones: [][]string{{"A"}},
		Gates: map[string]model.EpicGate{"A": {
			Members: []string{"old", "f"}, Deferrable: []string{"x"}, LiveHoldsOn: "rel", Threshold: "old ships",
		}},
		TagChecks: map[string]model.EpicTagCheck{"checked": {ProvidedBy: "old"}},
		ForbiddenEdges: []model.EpicForbiddenEdge{
			{From: model.EpicSelector{Epic: "old"}, To: model.EpicSelector{Milestone: "Z"}, Why: "never"},
			{From: model.EpicSelector{Tag: "t"}, To: model.EpicSelector{Epic: "old"}, Why: "never"},
		},
		Epics: []model.Epic{old, dependsOn("x", "A"), f, rel},
	}
}

func graphJSON(t *testing.T, g *model.EpicGraph) string {
	t.Helper()
	b, err := json.Marshal(g)
	require.NoError(t, err)
	return string(b)
}

// A rename changes the id in every place the graph stores it, and renaming
// back restores the graph byte for byte.
func TestRenameEpic_EverySiteAndBack(t *testing.T) {
	g := renameGraph()
	before := graphJSON(t, g)
	require.NoError(t, RenameEpic("old", "new")(g))

	after := graphJSON(t, g)
	assert.NotContains(t, after, `"old"`, "no stored id still says old")
	assert.Equal(t, "new", g.Epics[0].ID)
	assert.Equal(t, "new", g.Epics[2].DependsOn[0].ID)
	assert.Equal(t, []string{"new", "x"}, g.Epics[2].DependsOn[1].AnyOf)
	assert.Equal(t, "new", g.Epics[2].LiveAfter[0].ID)
	assert.Equal(t, []string{"new", "f"}, g.Gates["A"].Members)
	assert.Equal(t, "new", g.TagChecks["checked"].ProvidedBy)
	assert.Equal(t, "new", g.ForbiddenEdges[0].From.Epic)
	assert.Equal(t, "new", g.ForbiddenEdges[1].To.Epic)
	assert.Equal(t, "old ships", g.Gates["A"].Threshold, "text is content and stays")

	require.NoError(t, RenameEpic("new", "old")(g))
	assert.Equal(t, before, graphJSON(t, g))
}

// The gate's live_holds_on follows a renamed condition.
func TestRenameEpic_LiveHoldsOn(t *testing.T) {
	g := renameGraph()
	require.NoError(t, RenameEpic("rel", "release")(g))
	assert.Equal(t, "release", g.Gates["A"].LiveHoldsOn)
}

// A rename adds no lint error to a clean graph.
func TestRenameEpic_AddsNoLintError(t *testing.T) {
	g := renameGraph()
	g.ForbiddenEdges[0].To = model.EpicSelector{Milestone: "A"}
	g.ForbiddenEdges = g.ForbiddenEdges[1:]
	beforeErrs := countLintErrors(LintEpicGraph(g, nil))
	require.NoError(t, RenameEpic("old", "new")(g))
	assert.Equal(t, beforeErrs, countLintErrors(LintEpicGraph(g, nil)))
}

func countLintErrors(fs []EpicLintFinding) int {
	n := 0
	for _, f := range fs {
		if f.Severity == EpicSeverityError {
			n++
		}
	}
	return n
}

// An absent source is not found, an existing target is refused, and an
// empty or unchanged id is a usage error; none writes anything.
func TestRenameEpic_Refusals(t *testing.T) {
	g := renameGraph()
	before := graphJSON(t, g)

	var notFound *EpicNotFoundError
	require.ErrorAs(t, RenameEpic("nope", "new")(g), &notFound)

	var refused *EpicRenameRefusedError
	require.ErrorAs(t, RenameEpic("old", "f")(g), &refused)
	assert.Contains(t, refused.Error(), `"f"`)
	require.ErrorAs(t, RenameEpic("f", "old")(g), &refused, "the first epic's id is taken too")

	for _, to := range []string{"", "  ", "old"} {
		err := RenameEpic("old", to)(g)
		require.Error(t, err, to)
		assert.True(t, errors.As(err, &refused), to)
	}
	assert.Equal(t, before, graphJSON(t, g))
}

// The text an operator wrote is reported where it still names the old id,
// as a whole id: inside a longer word it is no mention.
func TestEpicTextMentions(t *testing.T) {
	g := renameGraph()
	g.Epics[1].Description = "follows old closely; not bold"
	g.ForbiddenEdges[1].Why = "nothing tagged t reaches old"
	require.NoError(t, RenameEpic("old", "new")(g))
	got := EpicTextMentions(g, "old")
	assert.Contains(t, got, EpicMention{Field: "forbidden_edges[1].why"})
	assert.Contains(t, got, EpicMention{Epic: "rel", Field: "acceptance"})
	assert.Contains(t, got, EpicMention{Epic: "x", Field: "description"})
	assert.Contains(t, got, EpicMention{Epic: "f", Field: "depends_on.why", To: "new"})
	assert.Contains(t, got, EpicMention{Epic: "f", Field: "live_after.why", To: "new"})
	assert.Contains(t, got, EpicMention{Milestone: "A", Field: "threshold"})
	assert.NotContains(t, got, EpicMention{Epic: "new", Field: "title"}, "Old with a capital is another word")
	assert.Empty(t, EpicTextMentions(&model.EpicGraph{Epics: []model.Epic{{ID: "a", Title: "bold"}}}, "old"), "inside a word is no mention")
	assert.Len(t, EpicTextMentions(&model.EpicGraph{Epics: []model.Epic{{ID: "a", Title: "old"}}}, "old"), 1, "the whole text is a mention")
}
