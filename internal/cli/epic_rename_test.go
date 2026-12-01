package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// renameProject is a git project with one task file bound to epic old,
// which epic later depends on and whose acceptance names old.
func renameProject(t *testing.T) string {
	t.Helper()
	dir := runProject(t)
	gitIn(t, dir, "init", "-q")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".tp"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".tp", "epics.json"), []byte(`{"version":1,"milestones":[["m1"]],
"epics":[
{"id":"old","title":"Old","milestone":"m1","root":true},
{"id":"later","title":"Later","milestone":"m1","acceptance":"ships after old","depends_on":[{"id":"old","why":"w"}]}]}`), 0o600))
	_, stderr, code := runTP(t, dir, "set", "--epic", "old")
	require.Equal(t, 0, code, "set --epic: %s", stderr)
	return dir
}

// taskFileEpic reads the epic the project's one task file names.
func taskFileEpic(t *testing.T, dir string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "*.tasks.json"))
	require.NoError(t, err)
	require.Len(t, matches, 1)
	body, err := os.ReadFile(matches[0])
	require.NoError(t, err)
	return decodeMap(t, string(body))["epic"].(string)
}

// tp epic rename renames the epic and its edges, moves the bound task file to
// the new id, and reports the text that still names the old one.
func TestEpicRename_RenamesTheGraphAndTheBinding(t *testing.T) {
	t.Parallel()
	dir := renameProject(t)
	stdout, stderr, code := runTP(t, dir, "epic", "rename", "old", "new")
	require.Equal(t, 0, code, "stderr: %s", stderr)
	out := decodeMap(t, stdout)
	assert.Equal(t, []any{map[string]any{"from": "old", "to": "new"}}, out["renamed"])
	files := out["task_files"].([]any)
	require.Len(t, files, 1)
	assert.Equal(t, []any{map[string]any{"epic": "later", "field": "acceptance"}}, out["mentions"])
	assert.Equal(t, "new", taskFileEpic(t, dir))

	stdout, _, code = runTP(t, dir, "epic", "export")
	require.Equal(t, 0, code)
	epics := decodeMap(t, stdout)["graph"].(map[string]any)["epics"].([]any)
	assert.Equal(t, "new", epics[0].(map[string]any)["id"])
	dep := epics[1].(map[string]any)["depends_on"].([]any)[0].(map[string]any)
	assert.Equal(t, "new", dep["id"])
}

// A taken id is refused and nothing changes, the task file included.
func TestEpicRename_RefusesATakenID(t *testing.T) {
	t.Parallel()
	dir := renameProject(t)
	_, stderr, code := runTP(t, dir, "epic", "rename", "old", "later")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, `already exists`)
	assert.Equal(t, "old", taskFileEpic(t, dir))
	_, _, code = runTP(t, dir, "epic", "rename", "nope", "x")
	assert.Equal(t, 4, code)
}

// A task file that cannot be read may bind the epic, so the rename exits 3
// before the graph changes.
func TestEpicRename_AnUnreadableTaskFileStopsItFirst(t *testing.T) {
	t.Parallel()
	dir := renameProject(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.tasks.json"), []byte("{"), 0o600))
	_, stderr, code := runTP(t, dir, "epic", "rename", "old", "new")
	assert.Equal(t, 3, code, "stderr: %s", stderr)
	body, err := os.ReadFile(filepath.Join(dir, ".tp", "epics.json"))
	require.NoError(t, err)
	assert.NotContains(t, string(body), `"new"`)
}

// An apply payload with no rename row never reads the bound task files, so
// one that cannot be read does not stop it.
func TestEpicRename_ApplyWithoutARenameReadsNoTaskFile(t *testing.T) {
	t.Parallel()
	dir := renameProject(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.tasks.json"), []byte("{"), 0o600))
	payload := filepath.Join(t.TempDir(), "rows.ndjson")
	require.NoError(t, os.WriteFile(payload, []byte(`{"op":"set","id":"later","field":"title","value":"Later on"}`+"\n"), 0o600))
	_, stderr, code := runTP(t, dir, "epic", "apply", payload)
	assert.Equal(t, 0, code, "stderr: %s", stderr)
}

// Renaming back within one payload leaves the binding as it was: the file is
// neither rewritten nor reported.
func TestEpicRename_ARoundTripRebindsNothing(t *testing.T) {
	t.Parallel()
	dir := renameProject(t)
	matches, err := filepath.Glob(filepath.Join(dir, "*.tasks.json"))
	require.NoError(t, err)
	before, err := os.ReadFile(matches[0])
	require.NoError(t, err)
	payload := filepath.Join(t.TempDir(), "rows.ndjson")
	require.NoError(t, os.WriteFile(payload, []byte(
		`{"op":"rename","from":"old","to":"mid"}`+"\n"+`{"op":"rename","from":"mid","to":"old"}`+"\n"), 0o600))
	stdout, stderr, code := runTP(t, dir, "epic", "apply", payload)
	require.Equal(t, 0, code, "stderr: %s", stderr)
	assert.Nil(t, decodeMap(t, stdout)["task_files"])
	after, err := os.ReadFile(matches[0])
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after))
}

// A bound file that cannot be written does not stop the others: each is
// tried, and the refusal names every file left behind with the command that
// rebinds it.
func TestEpicRename_AFileThatCannotBeWrittenIsNamed(t *testing.T) {
	t.Parallel()
	dir := renameProject(t)
	sub := filepath.Join(dir, "sub")
	require.NoError(t, os.Mkdir(sub, 0o750))
	matches, err := filepath.Glob(filepath.Join(dir, "*.tasks.json"))
	require.NoError(t, err)
	body, err := os.ReadFile(matches[0])
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(sub, "copy.tasks.json"), body, 0o600))
	require.NoError(t, os.Chmod(sub, 0o555))
	t.Cleanup(func() { _ = os.Chmod(sub, 0o750) })

	_, stderr, code := runTP(t, dir, "epic", "rename", "old", "new")
	assert.Equal(t, 3, code)
	assert.Contains(t, stderr, "sub/")
	assert.Contains(t, stderr, "--file")
	assert.Equal(t, "new", taskFileEpic(t, dir), "the writable file is rebound")
}

// A rename rewrites a task file binding, an operator decision, so under
// TP_UNATTENDED it exits 2 naming epic-binding.
func TestEpicRename_IsAnOperatorDecisionUnderARun(t *testing.T) {
	t.Parallel()
	dir := renameProject(t)
	_, stderr, code := runTPEnv(t, dir, []string{"TP_UNATTENDED=1"}, "epic", "rename", "old", "new")
	assert.Equal(t, 2, code)
	assert.Contains(t, stderr, "epic-binding")
	assert.Equal(t, "old", taskFileEpic(t, dir))
}

// An apply rename row renames as the command does, later rows may name the
// new id, and the binding follows the last name.
func TestEpicRename_ApplyRow(t *testing.T) {
	t.Parallel()
	dir := renameProject(t)
	payload := filepath.Join(t.TempDir(), "rows.ndjson")
	require.NoError(t, os.WriteFile(payload, []byte(
		`{"op":"rename","from":"old","to":"mid"}`+"\n"+
			`{"op":"set","id":"mid","field":"title","value":"Middle"}`+"\n"+
			`{"op":"rename","from":"mid","to":"new"}`+"\n"), 0o600))
	stdout, stderr, code := runTP(t, dir, "epic", "apply", payload)
	require.Equal(t, 0, code, "stderr: %s", stderr)
	out := decodeMap(t, stdout)
	assert.Len(t, out["renamed"], 2)
	assert.Equal(t, "new", taskFileEpic(t, dir))

	stdout, _, _ = runTP(t, dir, "epic", "export")
	first := decodeMap(t, stdout)["graph"].(map[string]any)["epics"].([]any)[0].(map[string]any)
	assert.Equal(t, "new", first["id"])
	assert.Equal(t, "Middle", first["title"])
}
