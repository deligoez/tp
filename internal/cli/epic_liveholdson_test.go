package cli_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// liveHoldsOnGraphJSON is track [A, B]: A's gate means "f is built" and hands
// its members' live holds to the release condition rel, which depends on
// nothing f needs. Feature f goes live only after text t.
const liveHoldsOnGraphJSON = `{
  "version": 1,
  "milestones": [["A", "B"]],
  "gates": {"A": {"members": ["f"], "live_holds_on": "rel"}},
  "epics": [
    {"id": "f", "title": "F", "milestone": "A", "root": true, "live_after": [{"id": "t", "why": "f goes live with t's text"}]},
    {"id": "t", "title": "T", "milestone": "A", "root": true},
    {"id": "rel", "title": "Release", "milestone": "A", "root": true, "condition": true, "acceptance": "the operator releases"},
    {"id": "b", "title": "B", "milestone": "B", "root": true}
  ]
}
`

// A gate that hands its live holds to a condition stays green on a done but
// live-held member, so B opens; the member still reports what holds it.
func TestEpicLiveHoldsOn_TheGateStaysGreenAndTheNextMilestoneOpens(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveHoldsOnGraphJSON)
	_, stderr, code := runTP(t, dir, "epic", "done", "f", "--evidence", "built")
	require.Equal(t, 0, code, "stderr: %s", stderr)

	stdout, _, code := runTP(t, dir, "epic", "gate", "A")
	assert.Equal(t, 0, code, "the gate is green: %s", stdout)
	gate := decodeMap(t, stdout)
	assert.Equal(t, "rel", gate["live_holds_on"])
	f := gate["members"].([]any)[0].(map[string]any)
	assert.Equal(t, "green", f["state"])
	assert.Equal(t, []any{"t"}, f["live_held_by"])

	stdout, _, code = runTP(t, dir, "epic", "ready")
	require.Equal(t, 0, code)
	var ids []string
	for _, r := range decodeMap(t, stdout)["ready"].([]any) {
		ids = append(ids, r.(map[string]any)["id"].(string))
	}
	assert.Contains(t, ids, "b", "B opened")
}

// The named condition carries the hold: not actionable as live_held, its done
// refused naming the member and its target, until the target is done.
func TestEpicLiveHoldsOn_TheConditionCarriesTheHold(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveHoldsOnGraphJSON)
	_, _, code := runTP(t, dir, "epic", "done", "f", "--evidence", "built")
	require.Equal(t, 0, code)

	stdout, _, code := runTP(t, dir, "epic", "export")
	require.Equal(t, 0, code)
	for _, e := range decodeMap(t, stdout)["epics"].([]any) {
		if m := e.(map[string]any); m["id"] == "rel" {
			assert.Contains(t, m["not_actionable"], "live_held")
		}
	}

	_, stderr, code := runTP(t, dir, "epic", "done", "rel", "--evidence", "released")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, `\"f\" goes live after \"t\"`)
	assert.Contains(t, stderr, "live_after=")

	_, _, code = runTP(t, dir, "epic", "done", "t", "--evidence", "signed")
	require.Equal(t, 0, code)
	_, stderr, code = runTP(t, dir, "epic", "done", "rel", "--evidence", "released")
	assert.Equal(t, 0, code, "stderr: %s", stderr)
}

// tp epic set writes the field; one naming an epic that is no condition, or
// no epic, is a live-holds-on error and the write is refused.
func TestEpicLiveHoldsOn_SetAndLint(t *testing.T) {
	t.Parallel()
	dir := epicGraphDir(t, liveAfterGraphJSON)
	_, stderr, code := runTP(t, dir, "epic", "set", "gates.A.live_holds_on=go")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	stdout, _, _ := runTP(t, dir, "epic", "gate", "A")
	assert.Equal(t, "go", decodeMap(t, stdout)["live_holds_on"])

	_, stderr, code = runTP(t, dir, "epic", "set", "gates.A.live_holds_on=t")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "live-holds-on")
	_, stderr, code = runTP(t, dir, "epic", "set", "gates.A.live_holds_on=nope")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "live-holds-on")

	_, stderr, code = runTP(t, dir, "epic", "set", "gates.A.live_holds_on=")
	require.Equal(t, 0, code, "an empty value unsets it: %s", stderr)
	stdout, _, _ = runTP(t, dir, "epic", "gate", "A")
	assert.Nil(t, decodeMap(t, stdout)["live_holds_on"])
}
