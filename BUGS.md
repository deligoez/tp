# BUGS — reproduced defects, fixed test-first

One line per defect: what the failing test asserts, and how to reproduce it. Each entry was
reproduced with a freshly built binary in a scratch project; the long transcripts are in the archived
backlog sidecars (`spec/backlog/ARCHIVE.md` gives the sha to read them at). Fix track: write the test
from the repro, watch it fail, fix, gate, review the diff, commit, **delete the line**. A defect whose
fix needs a design choice leaves this file for a decision note.

## Needs an operator decision

- **The stripped binary is over CLAUDE.md's 14MB.** `go build -ldflags="-s -w" -o tp ./cmd/tp`
  gives 14,783,954 bytes at v1.38.0 and 14,801,074 at v1.39.0, so the limit was crossed before
  1.39.0. Either the limit moves, or something leaves the binary (the dashboard's vendored deck.gl
  under `internal/dashboard/page/vendor/` is the largest embedded asset to measure first).

## Fix track

- **`TestRoleWriteHookStaysCheapOnADeepMissingPath` (`internal/cli/role_write_symlink_test.go`)
  fails under load.** Its deep/shallow ratio of the fastest of three runs is still a timing
  assertion. It failed once in the 1.38.0 mutation run's baseline coverage step, which runs every
  test per mutant and exited 3, and passed on the rerun. Reproduce: run
  `TP_MUT_PKGS="internal/engine internal/cli" ./scripts/mutation.sh` and watch its baseline step.
  The fix should assert the bound itself (the number of `dirname` steps the hook takes) instead of a
  wall-clock ratio.

## Decided elsewhere, not a fix

- **An auto-detected file list beyond 10 is cut per code role, and an inline spec excerpt stops at
  10 KB.** A named `--affected-files` list is not cut since v1.15.0, and every code role's round says
  `graded N of M` in `--record`, `--status` and `next_action`. The spec cut drops prose only: each
  spec-coverage checklist item carries its own `text`, and the marker names the path to read the rest.
  Measured on tp's shipped specs (`spec/1.20.0-measurements.md`): 21 of 22 audited specs exceed the
  cut, 65% of spec-coverage rows grade a section past it, and those rows hold 15 FAILs and 78
  PARTIALs, so the rest was read. The code roles' cut was measured from history in
  `spec/1.21.0-measurements.md`: half of their findings sit beyond rank 10 and are real, and yield does
  not follow churn. The constructed full-list round ran in v1.21.1 and showed one long prompt skims;
  the depth now comes from v1.22.0's task audit of every closed task's own files, and the cut stays
  (`spec/undecided.md`, *The divisible round*, closed).
