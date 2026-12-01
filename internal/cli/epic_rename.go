package cli

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/deligoez/tp/internal/engine"
	"github.com/deligoez/tp/internal/model"
	"github.com/deligoez/tp/internal/output"
)

// epicRename is one rename a write carried out, in the order it ran.
type epicRename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// epicRenameRefusedHint answers a rename refused before anything changed.
const epicRenameRefusedHint = "pick a new id no epic carries, different from the old one and not empty: tp epic lint lists the graph's epics"

func newEpicRenameCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename <old> <new>",
		Short: "Rename an epic id everywhere the graph stores it and in the task files bound to it; text that still names the old id is reported, not rewritten",
		Args:  cobra.ExactArgs(2),
		RunE:  runEpicRename,
	}
	epicIfRevisionFlag(cmd)
	return cmd
}

// runEpicRename implements tp epic rename (spec/backlog/epic-rename.md). It
// rewrites task file bindings, so under TP_UNATTENDED it is the operator's
// epic-binding decision.
func runEpicRename(cmd *cobra.Command, args []string) error {
	fenceEpicOperatorWrite("tp epic rename", engine.EscalateEpicBinding)
	var renames []epicRename
	opts := epicWriteOpts{ifRevision: epicIfRevision(cmd), renames: &renames}
	writeEpicGraphWith(opts, renameMutation(args[0], args[1], &renames))
	return nil
}

// renameMutation renames from to to and records the rename in renames once
// it succeeded.
func renameMutation(from, to string, renames *[]epicRename) func(*model.EpicGraph) error {
	return func(g *model.EpicGraph) error {
		if err := engine.RenameEpic(from, to)(g); err != nil {
			return err
		}
		*renames = append(*renames, epicRename{From: from, To: to})
		return nil
	}
}

// renameMentions lists the text of g that still names an old id of renames,
// each place once; nil when nothing was renamed.
func renameMentions(g *model.EpicGraph, renames []epicRename) []engine.EpicMention {
	if len(renames) == 0 {
		return nil
	}
	out := []engine.EpicMention{}
	for _, r := range renames {
		if slices.ContainsFunc(g.Epics, func(e model.Epic) bool { return e.ID == r.From }) {
			continue // a later row gave the old id to another epic
		}
		for _, m := range engine.EpicTextMentions(g, r.From) {
			if !slices.Contains(out, m) {
				out = append(out, m)
			}
		}
	}
	return out
}

// finalNames maps each id the renames started from to the id it ends as,
// following a chain of renames to its last name.
func finalNames(renames []epicRename) map[string]string {
	out := map[string]string{}
	for _, r := range renames {
		moved := false
		for orig, cur := range out {
			if cur == r.From {
				out[orig], moved = r.To, true
			}
		}
		if !moved {
			out[r.From] = r.To
		}
	}
	return out
}

// renameBoundIndex indexes the bound task files before a write that may
// rename, so an unreadable one exits 3 before the graph changes.
func renameBoundIndex() map[string][]string {
	bound, err := engine.EpicBoundFiles(".")
	if err != nil {
		output.Error(ExitFile, err.Error(), epicBoundFileHint)
		os.Exit(ExitFile)
	}
	return bound
}

// rebindRenamedFiles points every task file of bound tied to a renamed epic
// at its final name, each under its own lock, keeping bound_at: the binding
// is the same, only its name changed. It returns the files, sorted, as
// taskFileLabel names them; with write false it only names them.
// A file that cannot be rewritten does not stop the others: each is tried,
// and then the refusal names every file left behind with the command that
// rebinds it, exit 3 (4 when only a lock was held). An id renamed back to
// itself rebinds nothing.
func rebindRenamedFiles(bound map[string][]string, renames []epicRename, write bool) []string {
	files, failed := []string{}, []string{}
	code := ExitState
	names := finalNames(renames)
	for _, orig := range slices.Sorted(maps.Keys(names)) {
		final := names[orig]
		if final == orig {
			continue
		}
		for _, path := range bound[orig] {
			if !write {
				files = append(files, taskFileLabel(path))
				continue
			}
			if err := rebindTaskFile(path, orig, final); err != nil {
				if !errors.As(err, new(*engine.LockTimeoutError)) {
					code = ExitFile
				}
				failed = append(failed, fmt.Sprintf("tp set --epic %s --file %s (%v)", final, path, err))
				continue
			}
			files = append(files, taskFileLabel(path))
		}
	}
	if len(failed) > 0 {
		output.Error(code, "the graph is renamed, but these task files still name the old id: "+strings.Join(failed, "; "),
			"rebind each with the tp set --epic … --file … the message names")
		os.Exit(code)
	}
	slices.Sort(files)
	return files
}

// rebindTaskFile rewrites path's epic from orig to final under its lock,
// leaving a file that no longer names orig as it is.
func rebindTaskFile(path, orig, final string) error {
	return engine.WithFileLock(path, func() error {
		tf, err := model.ReadTaskFile(path)
		if err != nil {
			return err
		}
		if tf.Epic != orig {
			return nil
		}
		tf.Epic = final
		return model.WriteTaskFile(path, tf)
	})
}
