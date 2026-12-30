package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pinnedSurface is the command-and-flag surface tp ships, grown from the
// v0.34.2 baseline this guard was written against:
// one line per command — its name, a colon, then its long flags in byte order.
// The first line, whose name is empty, carries the root's persistent (global)
// flags. Shorthands are not listed, since a shorthand only exists alongside its
// long name.
//
// The baseline exists so a surface change is always deliberate. It began as
// spec/0.34.0.md §11 Non-Goal 3 — that release added no command and no flag —
// and it keeps its value for a release that does add surface: every task still
// to come is measured against it at every close, because the quality gate runs
// the suite, so an accidental flag is caught by the task after the one that
// added it.
//
// A release that does add a command or a flag updates this baseline in the same
// task that adds it; the constant's name stays version-free, so it never names
// a release it no longer pins.
// spec/0.35.0.md §3.1 adds `tp run` and §5.2 adds `tp escalate`, both listed below
// with the flags it ships — including §3.5's two read-only run sub-modes,
// `--status` and `--dry-run` — and §3.3 adds the three audit-side resolve flags
// (`--resolve`, `--resolve-all`, `--force`) an audit-fix unit disposes its row
// with; nothing else about the surface moves in that release.
//
// spec/0.36.0.md §4.2 adds `--role` to `tp review` and `tp audit`, and that is
// the only surface that release moves: it selects one entry from a panel the
// command already emits, so it appears on both commands and nowhere else.
//
// spec/1.0.0.md §7.1 adds `tp ground`, which arrived with no flags at all and
// gained them one task at a time: `--record`, `--status`, `--check` and
// `--units` are all listed below, each added by the task that registered it,
// and §7.1's table names no fifth. The baseline is checked in both directions,
// so a flag written here before the command registers it fails this guard
// rather than waiting for it. `--force` came later, with the refusal to
// re-emit over an unrecorded round whose spec changed: it is ground's explicit
// discard of that emission, the reading review's and audit's `--force` also
// take on their emission modes.
//
// spec/backlog/reconcile.md (v1.14.0) adds `--rewritten` to `tp review`, the
// mode that starts an epoch after a rewrite; no other surface moves.
//
// spec/1.3.0.md adds the `tp epic` parent, whose subcommands are listed by
// their own tasks; each subcommand has its own line, keyed by parent and name,
// so a flag registered on the wrong subcommand fails here (`tp epic` itself
// and `tp epic lint` register no flag of their own).
const pinnedSurface = `
: color compact file json no-color no-compact no-quiet quiet
add: bulk spec stdin
audit: affected-files affected-from-tasks base check findings force harness-note inbox merge output record record-inbox resolve resolve-all role status task-audit
blocked:
brief: prior
claim: all-ready claim-token session spawn takeover
claims: spawn
close: reason-file skip-gate stdin
commit: files
config: dry-run extract force resolved
dashboard: allow-host listen port
done: auto-commit batch claim-token commit covered-by files gate-passed reason-file skip-gate stdin
epic:
epic add: bulk if-revision stdin
epic apply: dry-run if-revision
epic claim: by if-revision release
epic done: evidence if-revision undo
epic export: md
epic layout: view milestone epic depth pack
epic gate: evidence if-revision met
epic import: force if-revision
epic link: any-of if-revision
epic lint:
epic milestone:
epic milestone add: after before if-revision new-track
epic ready: all owner unowned
epic remove: force if-revision
epic rename: if-revision
epic review: all check discard epic epics force from grant-round history milestone milestones name of-epic record record-inbox report resolve resolve-all role status to
epic scope:
epic set: if-revision
epic status: milestone open owner unowned
epic unlink: any-of if-revision
escalate: decision evidence option
export: list
found:
found add: alternative audit-row blocks expected location observed question reproduction task
found answer: cite expected location observed quote reproduction
found apply:
found decide:
found handback:
found settle: expected observed reject task
gate:
graph: from tag
ground: check force record status units
import: force spec
init: commit-strategy domain eject-roles epic force graph quality-gate
keep: list remove
land:
lint:
list: ids status tag
next: brief epic minimal peek
now: epic
plan: from level minimal
pool: live session stop-hook unresolved
ready: count epic first ids
remove: force
reopen:
report:
resume: epic
review: affected-files check diff-from docs-path final-round findings force harness-note inbox merge no-state output perspective record record-inbox report resolve resolve-all rewritten role round spec-inline status test-path verify
run: dry-run status
set: bulk epic local project workflow
show:
stats:
status:
unclaim:
use: clear
validate: project strict
`

// parseSurface reads pinnedSurface into per-command long-flag sets, keyed by
// command name with "" holding the globals.
func parseSurface(t *testing.T) map[string]map[string]bool {
	t.Helper()

	surface := map[string]map[string]bool{}
	for line := range strings.SplitSeq(strings.TrimSpace(pinnedSurface), "\n") {
		name, flags, ok := strings.Cut(line, ":")
		require.True(t, ok, "every baseline line names a command before a colon: %q", line)
		set := map[string]bool{}
		for flag := range strings.FieldsSeq(flags) {
			set[flag] = true
		}
		surface[name] = set
	}
	return surface
}

// TestNonGoals_NoCommandOrFlagIsAdded guards §11 Non-Goal 3 in the direction it
// can be crossed — a task registering one more command or one more flag — and
// in the other direction too, since removing a command or a flag is a behaviour
// change outside the sections §11 Non-Goal 1 enumerates.
func TestNonGoals_NoCommandOrFlagIsAdded(t *testing.T) {
	t.Parallel()
	baseline := parseSurface(t)
	registered, globals := registeredFlags()
	registered[""] = globals

	for _, command := range sortedKeys(registered) {
		shipped, known := baseline[command]
		if !assert.True(t, known,
			"the CLI registers `tp %s`, which the pinned surface does not list: adding a command updates the baseline in the same task", command) {
			continue
		}
		for _, name := range sortedKeys(registered[command]) {
			assert.True(t, shipped[name],
				"the CLI registers `tp %s --%s`, which the pinned surface does not list: adding a flag updates the baseline in the same task", command, name)
		}
	}

	for _, command := range sortedKeys(baseline) {
		flags, known := registered[command]
		if !assert.True(t, known,
			"the pinned surface lists `tp %s` and the CLI no longer registers it: dropping a command is a behaviour change outside the sections §11 Non-Goal 1 enumerates", command) {
			continue
		}
		for _, name := range sortedKeys(baseline[command]) {
			assert.True(t, flags[name],
				"the pinned surface lists `tp %s --%s` and the CLI no longer registers it: dropping a flag is a behaviour change outside the sections §11 Non-Goal 1 enumerates", command, name)
		}
	}
}
