package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// LiveRunTaskFiles names a nested task file only while its run lock is held,
// and skips the found-request file and a run state whose task file is gone.
func TestLiveRunTaskFiles_OnlyWhileTheLockIsHeld(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	tpDir := filepath.Join(root, ".tp")
	require.NoError(t, os.MkdirAll(tpDir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(tpDir, "config.json"), []byte("{}\n"), 0o600))
	specDir := filepath.Join(root, "docs", "spec")
	require.NoError(t, os.MkdirAll(specDir, 0o750))
	taskFile := filepath.Join(specDir, "a.tasks.json")
	require.NoError(t, os.WriteFile(taskFile, []byte("{}\n"), 0o600))
	require.NoError(t, os.WriteFile(RunStatePath(root, taskFile), []byte("{}"), 0o600))
	require.NoError(t, os.WriteFile(FoundRequestsPath(root, taskFile), []byte("{}"), 0o600))
	gone := filepath.Join(specDir, "gone.tasks.json")
	require.NoError(t, os.WriteFile(RunStatePath(root, gone), []byte("{}"), 0o600))

	assert.Empty(t, LiveRunTaskFiles(root), "no lock is held")

	acquired, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		assert.NoError(t, WithRunLock(taskFile, func() error {
			close(acquired)
			<-release
			return nil
		}))
	}()
	<-acquired
	defer func() { close(release); <-done }()

	assert.Equal(t, []string{taskFile}, LiveRunTaskFiles(root))
}
