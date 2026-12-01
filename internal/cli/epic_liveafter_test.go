package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// liveAfterGraphJSON is track [A, B]: feature f goes live only after text t,
// the go-live condition go depends on f, and A's gate needs f done, its
// threshold written. B opens after A.
const liveAfterGraphJSON = `{
  "version": 1,
  "milestones": [["A", "B"]],
  "gates": {"A": {"members": ["f"], "threshold": "the release is out"}},
  "epics": [
    {"id": "f", "title": "F", "milestone": "A", "root": true, "live_after": [{"id": "t", "why": "f goes live with t's text"}]},
    {"id": "t", "title": "T", "milestone": "A", "root": true},
    {"id": "go", "title": "Go", "milestone": "A", "condition": true, "acceptance": "the operator switches f on", "depends_on": [{"id": "f", "why": "go switches f on"}]},
    {"id": "b", "title": "B", "milestone": "B", "root": true}
  ]
}
`

// decodeMap decodes stdout as a JSON object.
func decodeMap(t *testing.T, stdout string) map[string]any {
	t.Helper()
	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &out), stdout)
	return out
}

// A live_after edge does not hold the work: f is ready while t is not done.
func TestEpicLiveAfter_DoesNotBlockReady(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveAfterGraphJSON)
	stdout, stderr, code := runTP(t, dir, "epic", "ready")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	var ids []string
	for _, r := range decodeMap(t, stdout)["ready"].([]any) {
		ids = append(ids, r.(map[string]any)["id"].(string))
	}
	assert.Contains(t, ids, "f")
}

// Once f is done and t is not, the gate reports f red with what holds it,
// the met record is refused naming t, and status lists f as live-held.
func TestEpicLiveAfter_HoldsTheGateAndShowsInStatus(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveAfterGraphJSON)
	_, stderr, code := runTP(t, dir, "epic", "done", "f", "--evidence", "built")
	require.Equal(t, 0, code, "the holder's own done is not refused: %s", stderr)

	stdout, _, code := runTP(t, dir, "epic", "gate", "A")
	assert.Equal(t, 1, code, "a held member keeps the gate red")
	members := decodeMap(t, stdout)["members"].([]any)
	f := members[0].(map[string]any)
	assert.Equal(t, "red", f["state"])
	assert.Equal(t, []any{"t"}, f["live_held_by"])

	_, _, code = runTP(t, dir, "epic", "done", "t", "--evidence", "text signed")
	require.Equal(t, 0, code)
	_, _, code = runTP(t, dir, "epic", "done", "t", "--undo")
	require.Equal(t, 0, code)

	_, stderr, code = runTP(t, dir, "epic", "gate", "A", "--met", "--evidence", "shipped")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, `\"f\" goes live after \"t\"`)
	assert.Contains(t, stderr, "live_after=", "the hint names the live_after way out")

	stdout, _, code = runTP(t, dir, "epic", "status")
	require.Equal(t, 0, code)
	ms := decodeMap(t, stdout)["milestones"].([]any)[0].(map[string]any)
	assert.Equal(t, []any{map[string]any{"id": "f", "by": []any{"t"}}}, ms["live_held"])
}

// A condition is refused done while an epic it depends on directly is
// live-held, and recorded once the target is done.
func TestEpicLiveAfter_ConditionWaitsForItsDependencies(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveAfterGraphJSON)
	_, _, code := runTP(t, dir, "epic", "done", "f", "--evidence", "built")
	require.Equal(t, 0, code)
	_, stderr, code := runTP(t, dir, "epic", "done", "go", "--evidence", "switched on")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, `\"f\" goes live after \"t\"`)
	assert.Contains(t, stderr, "live_after=", "the hint names the live_after way out")

	_, _, code = runTP(t, dir, "epic", "done", "t", "--evidence", "text signed")
	require.Equal(t, 0, code)
	_, stderr, code = runTP(t, dir, "epic", "done", "go", "--evidence", "switched on")
	assert.Equal(t, 0, code, "stderr: %s", stderr)
}

// A condition whose direct dependency is live-held is not actionable, with
// reason live_held, so no operator list asks for a decision tp refuses.
func TestEpicLiveAfter_ConditionIsNotActionableWhileADependencyIsLiveHeld(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveAfterGraphJSON)
	_, _, code := runTP(t, dir, "epic", "done", "f", "--evidence", "built")
	require.Equal(t, 0, code)
	stdout, stderr, code := runTP(t, dir, "epic", "export")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	var cond map[string]any
	for _, e := range decodeMap(t, stdout)["epics"].([]any) {
		if m := e.(map[string]any); m["id"] == "go" {
			cond = m
		}
	}
	require.NotNil(t, cond)
	assert.Contains(t, cond["not_actionable"], "live_held")
	assert.Equal(t, false, cond["actionable"])
}

// tp epic export carries the stored edge in graph and each epic's
// live_held_by, empty on an epic nothing holds.
func TestEpicLiveAfter_Export(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveAfterGraphJSON)
	stdout, stderr, code := runTP(t, dir, "epic", "export")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	out := decodeMap(t, stdout)
	held := map[string]any{}
	for _, e := range out["epics"].([]any) {
		m := e.(map[string]any)
		held[m["id"].(string)] = m["live_held_by"]
	}
	assert.Equal(t, []any{"t"}, held["f"])
	assert.Equal(t, []any{}, held["t"])
	stored := out["graph"].(map[string]any)["epics"].([]any)[0].(map[string]any)
	assert.Equal(t, []any{map[string]any{"id": "t", "why": "f goes live with t's text"}}, stored["live_after"])
}

// tp epic set writes live_after strictly; an any_of entry is refused.
func TestEpicLiveAfter_SetWritesTheList(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveAfterGraphJSON)
	_, stderr, code := runTP(t, dir, "epic", "set", "b", `live_after=[{"id": "t", "why": "b goes live with t"}]`)
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Contains(t, string(readEpicGraphFile(t, dir)), `"live_after": [`)

	_, _, code = runTP(t, dir, "epic", "set", "b", `live_after=[{"any_of": ["t", "f"], "why": "either"}]`)
	assert.Equal(t, 2, code)
}

// Removing a live_after target is refused without --force, naming the
// holder; with --force the edge goes too.
func TestEpicLiveAfter_RemoveGuardsTheTarget(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveAfterGraphJSON)
	_, stderr, code := runTP(t, dir, "epic", "remove", "t")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, `epics f depend on or go live after \"t\"`)

	_, stderr, code = runTP(t, dir, "epic", "remove", "t", "--force")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.NotContains(t, string(readEpicGraphFile(t, dir)), "live_after")
}
