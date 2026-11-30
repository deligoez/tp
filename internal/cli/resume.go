package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/deligoez/tp/internal/engine"
	"github.com/deligoez/tp/internal/model"
	"github.com/deligoez/tp/internal/output"
)

func newResumeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "resume [spec]",
		Short: "Report the lifecycle phase and the single next action (read-only)",
		Long: `The phase-agnostic resume oracle. From durable state alone (the task file,
the spec, .tp-review/, .tp/local.json, and git) it reports which lifecycle phase
the project is in and the concrete next action — the note a finishing agent
leaves for the next one. Read-only: it writes no file.

Output: {phase, spec, changes, kept, bookkeeping, next_units, round, last_failure,
next_action, blockers, found_queue}`,
		Args: cobra.MaximumNArgs(1),
		RunE: runResume,
	}
	addEpicFileFlag(cmd)
	return cmd
}

// resumeStart is the tree tp resume classifies and roots the round
// directories under: the working directory for a task file of this project,
// and the task file's own project root for one of another, since a report
// about that plan describes that tree, not this one
// (spec/backlog/project-layer-from-task-file.md).
func resumeStart(taskFilePath string) string {
	if taskFilePath == "" || engine.SameProjectRoot(filepath.Dir(taskFilePath), ".") {
		return "."
	}
	return engine.CanonicalProjectRoot(filepath.Dir(taskFilePath))
}

func runResume(_ *cobra.Command, args []string) error {
	applyEpicFileFlag()
	taskFilePath, specPath, tf := resolveCycle(args)

	result, err := engine.AssembleResumeLive(resumeStart(taskFilePath), taskFilePath, specPath, tf)
	if err != nil {
		var sce *engine.StateCorruptError
		if errors.As(err, &sce) {
			output.Error(ExitFile, sce.Error(), sce.Hint())
		} else {
			output.Error(ExitFile, err.Error())
		}
		os.Exit(ExitFile)
		return nil
	}
	if result.EpicNotice != "" {
		output.Notice("notice: " + result.EpicNotice)
	}

	// Kept under --compact: the SessionStart hook injects the compact form,
	// and that is the one place the notice reaches a stale session.
	stale := pluginStaleNotice(version, os.Getenv("CLAUDE_PLUGIN_ROOT"))
	if output.IsJSON() {
		out := resumeJSON(&result, flagCompact)
		if stale != "" {
			out["plugin_stale"] = stale
		}
		return output.JSON(out)
	}
	printResumeSummary(&result)
	if stale != "" {
		fmt.Printf("plugin: %s\n", stale)
	}
	return nil
}

// resolveCycle resolves the cycle a cycle-level command works on — its task
// file, its spec and its task set — the one way tp resume has always done it,
// so tp run discovers exactly the same target (§3.1).
//
// An explicit spec argument is authoritative and its adjacent <base>.tasks.json
// is used, an absent one counting as an empty task set (§4.1); with no
// argument the active task file is discovered and its spec derived from it.
// It exits rather than returning an error on a discovery or read failure, so a
// caller that returns from it is holding a resolved cycle.
func resolveCycle(args []string) (taskFilePath, specPath string, tf *model.TaskFile) {
	if len(args) == 1 {
		// A spec argument is authoritative: use its adjacent <base>.tasks.json,
		// treating an absent adjacent file as an empty task set (§4.1). Only
		// absence does: a file that is there but does not read or parse exits
		// 3, as the no-argument form does, rather than reading as an empty plan.
		specPath = engine.ResolveSpecArg(args[0])
		taskFilePath = engine.SpecAdjacentTaskFile(specPath)
		loaded, err := model.ReadTaskFile(taskFilePath)
		switch {
		case err == nil:
			tf = loaded
		case errors.Is(err, os.ErrNotExist):
			tf = &model.TaskFile{Spec: specPath, Tasks: []model.Task{}}
		default:
			output.Error(ExitFile, err.Error())
			os.Exit(ExitFile)
			return "", "", nil
		}
	} else {
		// No spec argument: discover the active task file and derive the spec.
		discovered, err := engine.DiscoverTaskFile(".", flagFile)
		if errors.Is(err, engine.ErrMultipleTaskFiles) || errors.Is(err, engine.ErrExplicitTaskFileMissing) {
			// Several task files, or an explicit --file / TP_FILE that is
			// not there: name the candidates or the path, as every other
			// command does, rather than claiming none was found.
			output.Error(ExitFile, err.Error())
			os.Exit(ExitFile)
			return "", "", nil
		}
		if err != nil {
			if unchosen := engine.UnchosenTaskFiles("."); len(unchosen) > 0 {
				output.Error(ExitFile, "no task file chosen: "+namedCandidates(unchosen),
					"pass a spec path, or choose one with tp use <file>")
				os.Exit(ExitFile)
				return "", "", nil
			}
			output.Error(ExitFile, "no task file found", "run tp init <spec> or pass a spec path")
			os.Exit(ExitFile)
			return "", "", nil
		}
		taskFilePath = discovered
		loaded, readErr := model.ReadTaskFile(discovered)
		if readErr != nil {
			output.Error(ExitFile, readErr.Error())
			os.Exit(ExitFile)
			return "", "", nil
		}
		tf = loaded
		specPath, _ = engine.ResolveSpecPath(discovered, loaded.Spec)
	}
	return taskFilePath, specPath, tf
}

// maxNamedCandidates bounds how many task files an error names before it
// counts the rest.
const maxNamedCandidates = 5

// namedCandidates lists task files relative to the working directory, the
// first maxNamedCandidates of them and a count of the rest.
func namedCandidates(paths []string) string {
	cwd, _ := os.Getwd()
	// git names the repository by its real path; a cwd reached through a
	// symlink would otherwise make every name climb out and back in.
	if resolved, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = resolved
	}
	names := make([]string, 0, maxNamedCandidates)
	for _, p := range paths[:min(len(paths), maxNamedCandidates)] {
		if rel, err := filepath.Rel(cwd, p); err == nil {
			p = rel
		}
		names = append(names, p)
	}
	if rest := len(paths) - len(names); rest > 0 {
		names = append(names, fmt.Sprintf("and %d more", rest))
	}
	return strings.Join(names, ", ")
}

// resumeJSON renders the resume result as JSON, stripping the human-facing
// fields under --compact: next_action.summary, each kept[].reason, and each
// blockers[].message, while keeping every machine-actionable field including
// blockers[].data (§4.2).
func resumeJSON(r *engine.ResumeResult, compact bool) map[string]any {
	nextAction := map[string]any{
		"command":       r.NextAction.Command,
		"brief_command": r.NextAction.BriefCommand,
		"payload":       r.NextAction.Payload,
	}
	if !compact {
		nextAction["summary"] = r.NextAction.Summary
	}

	kept := make([]map[string]any, 0, len(r.Kept))
	for _, k := range r.Kept {
		entry := map[string]any{"path": k.Path}
		if !compact {
			entry["reason"] = k.Reason
		}
		kept = append(kept, entry)
	}

	blockers := make([]map[string]any, 0, len(r.Blockers))
	for _, b := range r.Blockers {
		entry := map[string]any{"code": b.Code, "class": b.Class, "data": b.Data}
		if !compact {
			entry["message"] = b.Message
		}
		blockers = append(blockers, entry)
	}

	// §8.4: bookkeeping and the guidance note survive --compact — both are
	// decision-critical (the agent must commit bookkeeping, and the guidance
	// shapes how it drives the implement phase).
	bookkeeping := make([]map[string]any, 0, len(r.Bookkeeping))
	for _, b := range r.Bookkeeping {
		bookkeeping = append(bookkeeping, map[string]any{
			"path": b.Path,
			"kind": b.Kind,
			"ref":  b.Ref,
		})
	}

	// §4.1: next_units and round are the machine surface an unattended driver
	// parses, so they carry no human-facing field to strip and survive --compact
	// whole. The array is built with make so an empty one serializes as [] and
	// never as null — a driver distinguishing "no unit" from "no field" would be
	// distinguishing nothing.
	nextUnits := make([]map[string]any, 0, len(r.NextUnits))
	for _, u := range r.NextUnits {
		nextUnits = append(nextUnits, map[string]any{
			"kind":          string(u.Kind),
			"id":            u.ID,
			"brief_command": u.BriefCommand,
		})
	}

	out := map[string]any{
		"phase":        r.Phase,
		"spec":         r.Spec,
		"changes":      r.Changes,
		"kept":         kept,
		"bookkeeping":  bookkeeping,
		"next_units":   nextUnits,
		"round":        r.Round,
		"last_failure": r.LastFailure,
		"next_action":  nextAction,
		"blockers":     blockers,
	}
	if r.Guidance != "" {
		out["guidance"] = r.Guidance
	}
	if len(r.PendingCloses) > 0 {
		out["pending_closes"] = r.PendingCloses
	}
	if len(r.UnitBranches) > 0 {
		out["unit_branches"] = r.UnitBranches
	}
	if len(r.RunningUnits) > 0 {
		out["running_units"] = r.RunningUnits
	}
	if r.FoundQueue != nil {
		out["found_queue"] = r.FoundQueue
	}
	return out
}

// printResumeSummary writes the short human summary for a TTY (§4.1).
func printResumeSummary(r *engine.ResumeResult) {
	next := "—"
	if r.NextAction.Command != nil {
		next = *r.NextAction.Command
	}
	fmt.Printf("phase: %s\n", r.Phase)
	fmt.Printf("next:  %s — %s\n", next, r.NextAction.Summary)
	if r.NextAction.BriefCommand != nil {
		fmt.Printf("brief: %s\n", *r.NextAction.BriefCommand)
	}
	if len(r.NextUnits) > 0 {
		names := make([]string, 0, len(r.NextUnits))
		for _, u := range r.NextUnits {
			names = append(names, string(u.Kind)+" "+u.ID)
		}
		fmt.Printf("units: %s\n", strings.Join(names, ", "))
	}
	if r.Round != nil {
		fmt.Printf("round: %d\n", *r.Round)
	}
	if r.LastFailure != nil {
		fmt.Printf("last failure: %s %s exited %d — %s\n",
			r.LastFailure.UnitKind, r.LastFailure.UnitID, r.LastFailure.ExitCode, r.LastFailure.Summary)
	}
	if r.Guidance != "" {
		fmt.Printf("guidance: %s\n", r.Guidance)
	}
	if q := r.FoundQueue; q != nil {
		fmt.Printf("queue: %d open entries hold %d tasks\n", q.Open, q.Holds)
	}
	if len(r.Bookkeeping) > 0 {
		fmt.Printf("bookkeeping: %d tp-owned file(s) to commit\n", len(r.Bookkeeping))
	}
	if len(r.Changes) > 0 {
		fmt.Printf("unexplained changes: %d\n", len(r.Changes))
	}
	for _, b := range r.Blockers {
		fmt.Printf("blocker [%s] %s: %s\n", b.Class, b.Code, b.Message)
	}
}
