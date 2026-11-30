package engine

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// LiveRunTaskFiles returns the task files under root that a tp run is driving
// now: each run state in root's .tp/ whose task file exists and whose run lock
// is held. A read-only view takes it when discovery chooses no task file, which
// a project with several task files, or with them nested deeper than
// auto-detect looks, gets while its run is plainly working on one.
//
// The task file is read back from the run state's name, the CycleKey it was
// written under, and kept only when it names that same file again.
func LiveRunTaskFiles(root string) []string {
	tpDir := filepath.Join(root, ".tp")
	entries, err := os.ReadDir(tpDir)
	if err != nil {
		return nil
	}
	var live []string
	for _, e := range entries {
		taskFile, ok := runStateTaskFile(root, tpDir, e)
		if !ok {
			continue
		}
		if held, heldErr := RunLockHeld(taskFile); heldErr == nil && held {
			live = append(live, taskFile)
		}
	}
	return live
}

// runStateTaskFile returns the task file the run state entry e is named for,
// and false when e is not a run state or its task file is not there.
func runStateTaskFile(root, tpDir string, e os.DirEntry) (string, bool) {
	name := e.Name()
	if e.IsDir() || !strings.HasPrefix(name, "run-") || !strings.HasSuffix(name, ".json") {
		return "", false
	}
	key := strings.TrimSuffix(strings.TrimPrefix(name, "run-"), ".json")
	rel, err := url.PathUnescape(key)
	if err != nil || rel == "" {
		return "", false
	}
	taskFile := filepath.Join(root, filepath.FromSlash(rel)+".tasks.json")
	if RunStatePath(root, taskFile) != filepath.Join(tpDir, name) {
		return "", false
	}
	if info, statErr := os.Stat(taskFile); statErr != nil || info.IsDir() {
		return "", false
	}
	return taskFile, true
}
