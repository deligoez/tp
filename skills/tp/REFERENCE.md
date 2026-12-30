# tp — Reference

Detailed command reference, field formats, and operational details. For workflows and rules, see [SKILL.md](SKILL.md).

## Command forms

The inventory in [SKILL.md](SKILL.md) lists every command and flag in one line each. The tables
below are each form's full contract — what it prints, every refusal and its exit code — keyed by the
same form. A form the inventory states completely (`tp plan`, `tp list`, `tp status`, …) has no row
here. Field ranges and schemas follow in the sections after.

### Primary workflow and incremental
| Command | Contract |
|---------|---------|
| `tp commit <id> [reason]` | Stage + structured commit + record SHA; the task stays `wip` (no gate, no close: close with `tp done`); on a bound file whose epic is blocked it commits a `wip` task and refuses an `open` one at exit 1 with `blocked_by_epics` |
| `tp done <id> "reason"` | Single close with implicit claim + verification; runs the quality gate. On a bound file whose epic is blocked it closes a `wip` task and refuses any other at exit 1 with `blocked_by_epics`; the next-task counts leave the blocked tasks out |
| `tp done <id> --skip-gate "why"` | Skip gate execution, record `gate_skipped_reason` (needs user approval) |
| `tp done <id> --gate-passed` | Gate-less projects only: record an attestation; ignored when a gate is set |
| `tp done <id> --commit a --commit b` | Record multiple commits (hc flow); repeatable, duplicate exits 1; `commit_sha` mirrors `commit_shas[0]` |
| `tp done <id> --commit <sha> --claim-token <token>` | In an agent's own worktree: the claim token its brief names; a claim that carries one refuses a close without it (exit 2) or with another (exit 4, another agent took the task over) |
| `tp done --batch file.ndjson` | Batch close from NDJSON; a row's `commit` is a sha or an array of shas, and a row naming both `commit` and `commit_shas` fails while the other rows close |
| `tp resume [spec]` | Report phase + next action from durable state (reset-native, read-only; `--compact`); a bound file whose epic is blocked and holds no `wip` task reports the `epic-blocked` blocker and no implement unit; with no spec and no task file chosen, it exits 3 naming up to five of the task files git sees (v1.37.0) |
| `tp resume --epic <id>` | Work on the epic's bound task file, as `--file` would: its only one, or the only one not at `release`; otherwise exit 4 naming them, also as a `candidates` array of `--file` arguments (an epic with none bound, and an id the graph does not hold, each say so); with `--file` exit 2. `tp next` and `tp ready` take it too |
| `tp gate` | Run the resolved quality gate on this checkout and close nothing (v1.26.0): in a unit's worktree it gates the worktree; inside `tp run` it takes a gate slot; a pass there on a committed tree the gate left unchanged is recorded so the unit's `tp done` on the same tree, in its worktree or on the main tree, does not gate again. Exit 0 pass or no `quality_gate` (`gate_configured: false`), 4 fail, timeout or signal, 3 no or foreign task file |
| `tp brief [id]` | The unit brief (read-only): identity + scope fence + prior work + the task + the close recipe; claims nothing. It hands out work under `tp run`'s `touches` rule: an open task whose `touches` overlap a `wip` task claimed by a spawn or a session exits 4 naming that task, and with no id such a task is skipped; when that leaves none, the exit-4 payload is `tp next`'s, with `blocked`, `held` and `overlapping: [{id, held_by}]` |
| `tp brief <id> --prior <n>` | Override the prior-work recency cap (0-20; 0 = dependency entries only) |
| `tp run --status` | Report the current or last run: phase, units done, the accrual against each cap, its `time` (v1.37.0: `by_kind` `[{kind, units, seconds}]` finished attempts' unit time, `phases` `[{phase, started_at, ended_at, seconds}]` wall-clock spans with `ended_at` null while one runs, `rounds` `[{loop, round, seconds}]` the rounds this run drove from first role start to record end, `gate_seconds` and `gate_wait_seconds` null when no gate ran under a cap, `seconds_per_unit`), the attempts an in-flight run holds now (`running`), the last unit's exit code and log path, `stop_reason`, and `run_state` (`in_flight`/`crashed`/`stopped`); takes no run lock; exits 3 when no run state exists |
| `tp run --dry-run` | List the units the driver would execute next as `{phase, round, next_units}` and exit 0; spawns nothing, writes no run state, takes no run lock |
| `tp escalate --decision <name> --evidence <text>` | Record a decision only the operator can take and stop the unit: writes `$TP_RUN_DIR/$TP_UNIT_SEQ-escalation.json` and exits 2; `--decision` is one of `skip-gate`, `raise-review-cap`, `raise-audit-cap`, `raise-found-cap`, `import-force`, `audit-converge-on`, `accept-finding`, `discard-emission`, `epic-done`, `gate-met`, `epic-binding`, `grant-round`, `rewrite-past-blocking`, `other`; outside a run (no `TP_RUN_DIR`) it is a usage error |
| `tp escalate ... --option <text>` | Add a way forward the unit saw; repeatable, and `options` is `[]` when none is given |
| `tp next` | Resume WIP or claim next ready; a task wip under an agent spawn's claim is that agent's and never resumed, an open task `tp brief` would refuse for its `touches` overlap is passed over (`--peek` too), and screened again under the lock before the claim (exit 4 with `tp claim`'s message); when that leaves no task, the exit-4 payload lists each such task under `overlapping: [{id, held_by}]` and its message counts them; when agents hold every task that could run it exits 4 with `agent_held` and a hint (as does `tp brief` with no id, v1.29.4); on a bound file whose epic has a dependency not done it returns a `wip` task, else exits 4 with `{done: false, message, blocked_by_epics}` (`--peek` too), plus `operator: {decision, commands}` when every blocker is a condition; an unsatisfied any-of group adds `blocked_by_any_of` and the operator's `choices`; on a file with no task yet it exits 4 with `{done: false, message, phase, hint, command}`, `phase` the one `tp resume` reports |
| `tp next --peek` | Preview the next ready task without claiming; unlike plain `tp next` it ignores WIP |
| `tp next --brief` | Claim the task and return its brief (identity, scope, prior work, close recipe); `--brief` + `--minimal` exit 2 |

### Task state
| Command | Contract |
|---------|---------|
| `tp claim <id> [id...]` | open -> wip (batch: multiple IDs); on a bound file whose epic is blocked it exits 1 with `blocked_by_epics`. An open task whose `touches` overlap a `wip` task claimed by a spawn or a session is refused with `tp brief`'s message: one id (`--spawn` too) exits 4, several list it under `failed` |
| `tp claim --all-ready` | Claim all ready tasks at once, skipping one whose `touches` overlap a claimed task's; a file with no task yet exits 4 naming `tp resume`'s phase and next step |
| `tp claim <id> --spawn <tool_use_id> [--session <id>] [--claim-token <token>]` | Claim one task for an agent spawn (`claimed_by`); a wip task keeps `started_at`; another spawn's task is refused until `tp claim <id> --takeover` frees it. The plugin's Agent hook runs it from the brief's marker and claim token |
| `tp claims --spawn <tool_use_id>` | One line of JSON: the spawn's claimed tasks across every worktree, and which are `unaccounted` (neither done nor parked with `waiting`) |
| `tp pool --session <id> [--live <spawn>]... [--unresolved <n>]` | A coordinator session's slots: its wip claims as `landing`/`running`/`parked`/`orphans`/`respawn`/`unmerged`, `cap` (`run_max_parallel`), `free`, the `ready` tasks of its files, and `ask` with a `reason`; `--stop-hook` reads a Stop payload and prints only the block decision |
| `tp land` | In the coordinator's tree: pick each worktree agent's land request onto this branch and close its task (`landed`); a conflict or a red gate reopens the task (`reopened`), a conflict recording the agent's branch as its `conflict_branch`; this tree's own staged changes, or changes in the same paths, keep the request (`blocked`, exit 4); a request whose task is no longer `wip` under its claim is dropped (`dropped`), and one whose `done` task's branch lacks some of its commits is also named under `unlanded`. In the main worktree it commits the task file once per call under the effective `commit_strategy` (`commit`: tp's own under `builtin`, a one-commit `hc run` plan under `hc`), else, or with no hc on PATH, names it (`task_file_changed`); a landed worktree with nothing left in it is removed with its branch (`pruned`), any other is `kept` with its reason, and a landed task's earlier `conflict_branch` is pruned only while it stands at its recorded `conflict_sha` and each of its commits is carried by its own commit among those this land picked, else `kept` naming it. Output `{landed, reopened, blocked, dropped, unlanded, commit?, task_file_changed?, pruned, kept}` |
| `tp unclaim <id> [id...]` | wip -> open (clears `started_at` and `claimed_by`; batch; an open id is a no-op in `already_open`) |
| `tp reopen <id>` | done -> open (clears timestamps + SHAs) |
| `tp set <id> field=value` | Update field (managed fields protected); `waiting=<text>` on a wip task parks it, naming what it waits on; on an open task it holds the task out of the ready set (state `held`); one line, cleared by every close, claim and return to open |
| `tp set --workflow field=value` | Update workflow fields: `quality_gate` (attended only; `quality_gate=` removes the task override), `review_clean_rounds`/`audit_clean_rounds`, `review_converge_on`, `audit_converge_on` (default `all`; a write that changes the resolved value to `blocking` is fenced under `TP_UNATTENDED`), `gate_timeout_seconds`, `review_max_rounds`/`audit_max_rounds`, `found_max` (v1.31.0: default 5, 0 uncapped; raising it, or setting 0, is fenced under `TP_UNATTENDED` as `raise-found-cap`), `lock_timeout_seconds`, and the seven run caps `run_max_units`, `run_max_wall_clock_seconds`, `run_max_budget_usd`, `run_max_unit_budget_usd`, `run_max_unit_retries`, `run_max_parallel` (v1.19.0: the implement pool's slots, see "Implement pool"), `run_max_parallel_gates` (v1.26.0: the most quality gates a run runs at once, 0 = no cap; "Gate slots") |
| `tp set --workflow task_audit_roles='["go-safety"]'` | Replace the code roles that audit each closed task's own files (v1.22.0; replace semantics; exit 2 on a non-array, a duplicate or `spec-coverage`; `--project` writes `.tp/config.json`) |
| `tp set --workflow runner=…` / `notify_cmd` | **Not settable.** `runner` is `unknown workflow field` (exit 2) — hand-write it under `workflow` in `.tp/config.json` or a task file; `notify_cmd` is a top-level key of `.tp/local.json` only. Both name a command the driver executes |
| `tp set --workflow checks='[{"class":"s","cmd":"c"}]'` | Replace the mechanical-checks list (JSON array; `class` kebab-case unique, `cmd` non-empty) |
| `tp set --workflow --project worktree_setup_cmd=<command>` | The command each new pool worktree runs before its unit (v1.24.0; "Implement pool"). Read only from the project layer: the task-layer form exits 2 naming this one. Setting or changing it is an operator decision (exit 2 under `TP_UNATTENDED`, escalate `other`) |
| `tp set --local defaults.<flag>=<bool>` | Set a CLI flag default (`compact`/`quiet`/`no_color`) |
| `tp set --bulk sets.ndjson` | Bulk update from NDJSON {id, field, value} |
| `tp set --epic <id>` | Bind the task file to an epic of `.tp/epics.json` (`--epic ""` removes it); an id the graph does not hold, a condition or a done epic exits 1 and writes nothing. A file bound to an epic the graph does not hold, or with no graph file, behaves as unbound, and `tp next`/`ready`/`claim`/`resume` say so on stderr. Under `TP_UNATTENDED` it exits 2, `--epic ""` too (escalate `epic-binding`) |

### Query
| Command | Contract |
|---------|---------|
| `tp ready` | Deps-satisfied tasks (--first, --count, --ids); on a bound file whose epic is blocked every mode prints `{ready: [], blocked_by_epics}` and `--first` exits 4 |
| `tp config` | Effective configuration as JSON, `epic.threshold_placeholder` beside `workflow` (`--resolved`; `--extract [--dry-run\|--force]` hoists policy shared by ALL task files into `.tp/config.json`) |
| `tp export` | Print the read model of the task file `--file` names or discovery finds, as JSON, and write nothing: `{version, path, spec, epic, bound_at, imported_at, sections, tasks, loops, resume}`. `version` is 1; `sections` the spec's sections `{anchor, heading, line, paragraphs: [{anchor, line, text}]}`; each task the stored task plus `state` (`ready`, `waits_on_task`, `waits_on_epic`, `held` for an open task with `waiting` set, or its `wip`/`done` status) and `waits_on`; `loops.{ground,review,audit}` each `{cap, clean_rounds_needed, streak, rounds}`, each recorded round `{round, recorded_at, findings` (ground: `fails`)`, clean, snapshot_diff}`, a review round with its `finding_rows`; `resume` the `tp resume` view; `epic`, `bound_at` and `imported_at` null on a file without them. Runs under `TP_UNATTENDED`; no task file, or one it cannot read, exits 3 |
| `tp export --compact` | The same with each section's paragraphs, each task's description and each round's `snapshot_diff` and `finding_rows` dropped (`snapshot_diff` null), and `resume` compacted as `tp resume --compact` |
| `tp export --list` | Print one row per `*.tasks.json` git sees in the repository, bound or not, and write nothing: `{version, files}`, each row `{path, title, epic?, epic_state?, phase, tasks: {open, wip, done}, review, audit, next_step, escalations?, content_hash}` — `title` the spec's first heading, `epic_state` the epic's derived status, `phase` and `next_step` what `tp resume <file>` reports, `review`/`audit` each `{round, state}`, `escalations` its escalate blockers, `content_hash` the SHA-256 of the task file's and its spec's bytes; rows in phase order, escalated rows first within a phase, then by path. A file that cannot be read keeps a `{path, error}` row, last. Exits 0, with `files: []` when there is no task file; runs under `TP_UNATTENDED` |
| `tp now [--epic <id>]` | Print the one payload the plugin's pane polls, and write nothing: `{project, task_file, phase, next_action, needs_you, tasks, held, landing, ready, run, epics}`. `project` is the project root's base name; `task_file` the resolved task file relative to it (when `--file`, `TP_FILE`, `tp use` and auto-detect choose none, the one task file a live `tp run` drives, if exactly one does; v1.36.2); `phase` and `next_action` what `tp resume` reports (`next_action` its summary: the agent's line, which may name a tp command, as `needs_you` is the person's); `needs_you` each `{kind, text, id?, code?}` with `kind` one of `blocker`, `decision` (a blocker naming an operator decision, or an escalation record of a named decision; records in unit sequence order), `escalation` (an `other` escalation), `cap` (a review or audit round cap), `land` and `run` (a crashed run, or one stopped for any reason but `converged` or `no-units`, `id` its last unit; an `escalation` stop only when none of its records can be read), and `text` a plain sentence that names no command or flag (an agent-clearable blocker is left out; an escalation's evidence is never shown), and `code` a stable word a reader can word in its own language: a `run`'s stop reason or `crashed`, an escalation record's decision name, a blocker's code (also under `decision`) or `no-active-file`, a `cap`'s workflow field (`review_max_rounds`, `audit_max_rounds`), `land-request` for `land`; `tasks` `tp status`'s counts `{total, done, wip, open, ready, blocked, held}`; `held` every `wip` task not in `landing` `{id, title, holder, since, worktree, attempt}`, `holder` `run` (an in-flight run's running implement slot or pool member, a pool member staying the run's through its integration and main gate, or a unit a dead driver left running; `worktree` and `attempt` are its latest row's), `agent` (a spawn's claim) or `you`; `landing` the land requests `tp land` would land `{id, title, since}`, a request that cannot be read named on stderr; `ready` the first five ready tasks `{id, title}` in `tp ready`'s order; `run` the current or last run as `tp run --status` reports it without `last_unit`, plus `last_finished` `{kind, id, attempt, exit_code, duration_seconds}`, the exited unit that ended last by `started_at` plus `duration_seconds`, by sequence within a second (null when none has); `epics` each epic `{id, name, done, total, state}` of the task file's own project's graph (with `--epic`, that epic alone), `done`/`total` the tasks of its bound files and `state` `done` or `open`, a task file that cannot be read skipped with a stderr notice. `run` also carries `time` (v1.37.0), as `tp run --status` does; `rounds` is the cycle's recorded `{review, audit, task_audits}` (zeros with no round state, null when it cannot be read); `ahead`, in the implement phase only, is `{tasks, estimate_minutes, ratio, sample, minutes}`: the tasks not done, their summed estimate, and that estimate scaled by `ratio`, the median actual-to-estimate ratio over the `sample` measured done tasks of every task file git sees (null below five, `minutes` then the raw estimate); it is work time, not a finish time (spec/backlog/run-time-stats.md). Every list is present; `task_file`, `tasks` and `run` are null when there is none, `epics` when there is no epic graph. Exits 0 in a project with no task file (`.tp/` found; `phase` and `next_action` empty, `epics` still read) and in one with several task files, or with task files git sees deeper than auto-detect looks, and none chosen by `--file`, `TP_FILE` or `tp use` (`task_file` and `tasks` null, `phase` and `next_action` empty, a `blocker` need coded `no-active-file`, `epics` still read), 2 for `--epic` with `--file`, 3 outside a project, for a named task file that does not exist, or on an unreadable task file, 4 for an `--epic` the graph does not hold or one with no bound task file |
| `tp dashboard [--port N] [--listen IP] [--allow-host NAME]` | Serve the read-only dashboard on `127.0.0.1` unless `--listen` (port 7377 unless `--port`, a free port when 7377 is taken and `--port` was not passed) and print its URL; it writes nothing to the repository. Its endpoints, payloads, page and exit codes are in `tp dashboard` below |

### Spec & validation
| Command | Contract |
|---------|---------|
| `tp lint spec.md` | Spec quality + structured elements + duplicate lines/paragraphs + numbering gaps + orphan list items + broken cross-refs. Also reports `floor_size`, `cut` and `review_panel` on every invocation — one round's grading cost and the round-1 reviewer panel, with no threshold and no gate |
| `tp review spec.md --perspective code-audit --affected-files src/a.go` | Code audit with source file injection (never reads `--findings`; passing it exits 2) |
| `tp review spec.md --round N --findings file.ndjson` | Multi-round with previous findings exclusion. In the default stateful mode N must equal the state-derived round, else exit 2 (`drop --round, or use --no-state`). A passed `--round` exits 2 under `--record`, `--status`, `--merge`, `--resolve`, `--resolve-all`, `--report`, `--verify`, `--record-inbox` and `--perspective documentation`/`testing`/`regression` |
| `tp review spec.md --round N --final-round --affected-files src/a.go` | Final round with mandatory code read-through; `--final-round` needs `--round` ≥ 2, and N must equal the state-derived round as above (exit 2) |
| `tp review spec.md --affected-files a.go --affected-files b.go` | Inject source files into every default review prompt (repeat the flag per file; it does not split commas) |
| `tp review --merge r1.ndjson r2.ndjson -o merged.ndjson` | Merge + dedup findings; reports `inputs` as `{path, parsed, skipped}` per file. All-empty inputs (a converged round) exit 0 and write a zero-byte `-o` file; an input with content lines and zero parsed exits 1; a missing input exits 3; no inputs exit 2 |
| `tp review spec.md --perspective documentation --docs-path docs/` | Documentation perspective; `--docs-path` is required with it |
| `tp review spec.md --perspective testing --test-path internal/` | Testing perspective; `--test-path` is required with it |
| `tp review --resolve findings.ndjson <idx> <disposition> "evidence"` | Mark one finding fixed/wontfix/duplicate; `<idx>` is **0-based**; a file no round lists reports `recorded_round: false`. Once every finding of the file is disposed, `next_step` names the next review round when one is `fixed` (under `TP_ROUND`, that the run emits it), else `tp review <spec> --status` (v1.34.0; until then `--verify`, the tail protocol's check before a record). `--resolve-all` reports the same `next_step` |
| `tp review --resolve-all findings.ndjson <fixed\|wontfix\|duplicate> "evidence"` | Dispose of **many** findings in one call (evidence required for wontfix/duplicate) — the way to accept all surviving non-blocking findings under one justification |
| `tp review --resolve ... --force` | Force re-resolve already resolved findings. On an emission, `--force` discards an unrecorded round whose spec changed (else exit 3; exit 2 under `TP_UNATTENDED`) |
| `tp review spec.md --diff-from old-spec.md` | Diff-based review; overrides the snapshot baseline and forces the inline diff block at any round |
| `tp review spec.md --spec-inline` | Embed the spec inline, cut at 10,000 bytes and named in `spec_truncated` when cut (default is reference mode) |
| `tp review spec.md --record-inbox` | Record a review round from its inbox; refuses (exit 3) while a role of the round has no file (v1.20.0), naming the inbox it read. A role may write its rows in parts, `round-<N>-<role>.<part>.ndjson` beside its file, and every part is read (v1.32.0) |
| `tp review spec.md --inbox <dir>` | Roles write to, and `--record-inbox` reads from, `<dir>/review-inbox/<base>-<hash>/round-<N>-<role>.ndjson` in place of the state directory's inbox, for roles that may not write in the checkout (v1.32.0; the per-spec folder since v1.34.0, so several specs share one inbox: the spec's base name, then 8 hex digits of the SHA-256 of its path relative to the repository's top level). Name it on the emission, each `--role` emission and the `--record-inbox`; `TP_ROUND_DIR` still wins under `tp run`. A round so recorded stores the absolute inbox on its `state.json` entry (`inbox`, v1.36.0; review and audit), and `next_action` names `--inbox <dir>` on the next round's emission and record — for audit in place of `--record <file>`; so do `--resolve`'s `next_step` and `tp resume`'s commands (v1.36.1) |
| `tp review spec.md --record merged.ndjson` | Record a review round from a file; auto-numbers R, freezes the count + clean flag, returns `next_action`. Over a round emitted with its roles list it exits 3 and names `--record-inbox` (v1.21.0) |
| `tp review spec.md --record ... --harness-note "<text>"` | Record the round's orchestrator-wrapper framing (requires `--record`; alone → exit 2) |
| `tp review spec.md --status` / `--status --check` | Loop state / exit 0 only when the loop is `done` AND every check passes |
| `tp review spec.md --rewritten "<evidence>"` | Start an epoch after a rewrite: rounds that read an older text stop feeding both phases' carried findings ("Epochs"); one whose cut holds an unresolved blocking review row is the operator's `rewrite-past-blocking` (exit 2 under `TP_UNATTENDED`; by hand it runs and reports `cut_blocking`) |
| `tp review spec.md --perspective regression` | Standalone regression pass (needs state R≥2, or `--diff-from` + `--findings`) |
| `tp review spec.md --no-state` | Disable all state reads/writes; restores pre-0.23.0 manual `--round` numbering |
| `tp review spec.md --role <name>` | Emit only that role's prompt. A name the round does not emit but tp recognises exits 0 with an empty `prompts[]`; a name it recognises nowhere exits 2 and writes nothing |
| `tp audit spec.md` | Post-implementation audit: verify code matches spec. With no change in the working tree or since the last tag, audits the done tasks' commit files (`tasks-fallback`, v1.30.0); no audit-able file otherwise → exit 4 with `suggested_files` + hint |
| `tp audit spec.md --affected-files src/a.go` | Manual file selection (comma or repeated; each path cleaned, made repo-relative and deduped) |
| `tp audit spec.md --affected-from-tasks` | Audit exactly the files touched by done tasks' `commit_shas` |
| `tp audit spec.md --role <name>` | Emit only that role's prompt; same three name classes as `tp review --role` |
| `tp audit spec.md --findings review.ndjson` | Also verify review findings were addressed (routed to spec-coverage) |
| `tp audit spec.md --record results.ndjson` | Record an audit round (non-PASS rows = findings); independent sequence |
| `tp audit spec.md --task-audit [--role <name>]` | Emit the task audit due now: the code roles of `task_audit_roles` over a batch of at most ten files from closed tasks' commits (a full batch mid-phase, the last partial one once every task is done); `task_audit` is null when none is due and `owed` says whether a closed task still owes one |
| `tp audit spec.md --task-audit --record-inbox` | Record the emitted task audit from its roles' inbox files, whole or in `.<part>.ndjson` parts (v1.32.0); exit 1 on a missing role file or a row on an item the batch did not ask. A task audit counts toward no round budget; its rows join the audit's carried set |
| `tp audit spec.md --record-inbox` | Record the emitted audit round from its roles' inbox files (v1.32.0): each role the emission's `round-<N>.pools.json` names, its whole file and its `round-<N>-<role>.<part>.ndjson` parts, read and deduplicated as `--merge` does and recorded as `--record` records a file; a `(role, item_id)` group whose rows disagree keeps every row and is named under `conflicts`, as `--merge` names it. Exit 3 when no emission is on disk or a role has no file, naming the inbox read; exit 1 on a skipped line or a row naming another role. Takes only the spec, `--inbox` and `--harness-note` |
| `tp audit spec.md --inbox <dir>` | As `tp review --inbox`: role files under `<dir>/audit-inbox/<base>-<hash>/` (`<dir>/task-audit-inbox/<base>-<hash>/` with `--task-audit`), read back by `--record-inbox` given the same flag (v1.32.0) |
| `tp audit spec.md --base <git-ref>` | Diff against a git ref to detect the audited files (omit for staged + unstaged) |
| `tp audit --merge r1.ndjson r2.ndjson -o results.ndjson` | Merge per-role audit results; rows sharing `role`+`item_id` collapse only when their verdict agrees, and disagreeing groups are named under `conflicts`; same `inputs` accounting and same exit 1 on an input that parsed nothing; adds `by_severity` over the non-`PASS` rows on any round holding one (survives `--compact`) |
| `tp audit spec.md --status` / `--status --check` | Audit loop state / exit 0 only when the loop is `done`. With one round left under `audit_max_rounds` and the loop open, `next_action` (here and at `--record`) adds that the next round is the last the cap allows and that the loop ends `done_by: cap` once its findings are dispositioned (v1.32.0) |
| `tp audit results.ndjson --resolve <selector> <disposition> "<evidence>"` | Dispose audit rows — a 0-based index names one row, a `role:item_id` key every non-PASS row under it (`disposed` counts them); disposition is fixed/wontfix/duplicate (results NDJSON is the positional, a spec → exit 2) |
| `tp audit results.ndjson --resolve-all <disposition> "<evidence>"` | Dispose every undisposed non-PASS row (PASS rows are skipped); add `--force` to re-resolve rows already carrying a disposition. On an emission, `--force` discards an unrecorded round whose spec changed (else exit 3) |
| `tp ground spec.md` | Check the spec's claims against the world before review is told they hold: emits one prompt carrying the floor's index, and writes the snapshot plus the floor derived from it. From round 2 on, the prompt asks only for what the round owes: a unit whose text has not changed since the round before decided it is marked `(carried)` in the index and is not asked about again. The index still lists every unit — the narrowing is the ask, never the floor — and the floor file on disk stays the unmarked index the round is graded against |
| `tp ground spec.md --force` | Discard an unrecorded round whose spec changed and emit over it (without it, exit 3); exit 2 under `TP_UNATTENDED` and on every mode but the emission |
| `tp ground spec.md --record rows.ndjson` | Record a ground round: validates every row, then writes `ground-round-N.ndjson` beside the floor that emission froze — never re-deriving one from the spec as it now stands. A round that would record **nothing at all** — no payload rows and nothing carried — exits 1; an empty payload whose every unit carries is legal and exits 0. No prior emit exits 3 |
| `tp ground spec.md --units` | Print the floor's units with their full text, one per line: `<unit_id>\t<text_sha>\t<text>`, in emission order. The index in the prompt carries no unit text, so this is the one call that says where each unit ends. It derives from the spec **as it now stands**, not from the round's frozen snapshot, so the two join on `unit_id` only while the spec has not been edited since the emission — one inserted sentence renumbers every unit below it. Compare each line's `text_sha` against the index row of the same id before grading; a row carrying the index's own cells records at exit 0 whatever text was read, so nothing downstream can catch the mismatch. Plain text on stdout, not JSON, and it writes nothing — no round is emitted |
| `tp ground spec.md --status` | Report the latest EMITTED round's coverage — dispositioned over emitted floor units — with the reader-added and off-floor counts that move neither side, the `cut` count of units the arms dropped, and the per-verdict breakdown that says what the round found. No emitted round exits 3 |
| `tp ground spec.md --status --check` | The same report, read back as an exit code: 1 while a floor unit carries no disposition, while the emitted floor is empty but `cut` is positive, or while the latest round holds a `FAIL` (`PARTIAL`, `QUESTION` and `UNVERIFIABLE` do not fail it); `--check` without `--status` exits 2 |
| `tp validate --project` | Cross-spec workflow drift (informational; `--strict` → exit 1) |

### Epic graph
| Command | Contract |
|---------|---------|
| `tp epic lint` | Lint `.tp/epics.json` and write nothing: `{errors, warnings, findings[]}`, each finding `{rule, severity, epics, message}`, `severity` `error`, `warning` or `info` (counted in neither); exit 0 with no error-severity finding, 1 with one, 3 with no graph file. The rules are in README.md's lint rule table |
| `tp epic export` | Print the plan as JSON and write nothing, the contract a view of the plan reads: `{version, generated_at, critical_path, graph, milestones, epics, slices, lint}`. `version` is the schema version (2 since v1.7.0, the graph keeping its own 1; v1.8.0's keys are additive); `generated_at` the RFC 3339 UTC time of the derivation, so two exports of an unchanged repository differ in it alone; `critical_path` is `tp epic status`'s top-level one; `graph` is `.tp/epics.json` as stored; `milestones` is `tp epic status`'s full report, `operator.threshold_rewrites` included, each entry adding `state: {members_done, members, threshold}` — gate members green of members (done, and since v1.38.0 no `live_after` target undone), deferrable epics in neither count, and `threshold` one of `written`, `absent`, `placeholder`, `met`; `lint` is `{errors, warnings, info}`, `tp epic lint`'s counts, kept under `--compact`; `epics` each `{id, title, milestone, condition, status, done_at, files, downstream?, actionable?, not_actionable?, moot?, held_by, blocked_by, held_by_any_of, blocked_by_any_of, blocked, held, live_held_by}` — `live_held_by` (v1.38.0) the epic's `live_after` targets not done, `[]` when none; `downstream` (`ready`'s without `dependents_by_milestone`) on a not-done epic that is not moot, `actionable` on a condition, `not_actionable` on an undone condition that is not actionable, `moot: true` in place of both on a moot epic, `held_by` its undone conditions among its plain dependencies, `blocked_by` every undone one, `blocked_by_any_of` one member list per unsatisfied any-of group, `held_by_any_of` those of conditions alone, `blocked` and `held` whether a list of their kind is not empty, and `layout` `{lane, lane_kind, column, row}` the epic's place on the map (`lane` the index among the lanes, the main lane 0, parallel lanes next, the triggered lane of milestones whose `opens_after` is an explicit `[]` last; `lane_kind` `main`, `parallel` or `triggered`; `column` the milestone's opening depth; `row` the epic's place inside its milestone, the same on every export of one graph), absent on an epic whose milestone no track lists — every bound file `{path, phase, tasks: {open, wip, done}, review, audit, ground, bound_at?, imported_at?}` with `path` repo-relative, `bound_at`/`imported_at` the task file's two times when it carries them, `phase` the one `tp resume` reports and each loop `{round, state}` (`none`, `open`, `stale`, `cap_reached`, `done`; ground `complete` once every emitted unit is dispositioned); `slices` every epic review slice `{dir, key, round, state, grantable, max_rounds, grants_spent, stale_units, purpose_stale_units, open_by_role}`, the last four as the slice's own status prints them, and no per-round history (the slice's history in `tp epic review` carries it), `key` null for a slice recorded before v1.5.0 until its next emission unless its recorded rounds name its units, `state` adding `in_flight` for an emitted round not yet recorded. Exit 0; 3 with no graph file or an unreadable bound file or review state |
| `tp epic export --md` | Print `.tp/epics.json` as one Markdown table per milestone, in track order — columns id, title, tags, depends on (`id: why`, `; `-separated), and when the graph declares `owners` an owner column after tags, each epic's handles in the order written (v1.23.0) — and write nothing; epics in no track's milestone follow in their own tables. Exit 3 with no graph file |
| `tp epic layout [--view …] [--milestone <m>] [--epic <id>] [--depth <n>] [--pack rows\|tree]` | Print one view of the epic map laid out and write nothing: exactly the JSON `tp dashboard`'s `/api/layout` serves for the same parameters, derived by the same code, so a tool draws the map without a server (v1.28.0). `--view` (`plan`, `milestones`, `scope`, `neighbourhood`) defaults to `plan`; `scope` needs `--milestone`, `neighbourhood` needs `--epic` and takes `--depth` (default 2, clamped to 1-4); `--pack` is `rows` (default) or `tree`. Each epic node carries `title`, `state` (`tp epic export`'s `status`: `planned`, `claimed`, `specced`, `in_progress`, `done`), `status` (the map's mark: `ready`, `blocked`, `held`, `waiting`, `moot`, or past planned the lifecycle `claimed`, `specced`, `in_progress`, `done`), `hold` (`held` or `blocked`, drawn over a started epic's mark) and `downstream` (the export's `{longest_chain, dependents, dependents_open}`); a milestone node of `milestones` carries none of them. Exit 0; 2 for a view outside the set, a flag the view does not take or its required one missing, a non-integer depth or an unknown pack; 3 with no graph file or an unreadable bound file; 4 for a milestone no track lists or an epic the graph does not hold |
| `tp epic add '<json>'` / `tp epic add --stdin` | Add one epic (`{id, title, milestone, tags?, depends_on?: [{id, why}], live_after?: [{id, why}], acceptance?, description?, root?, condition?, owner?, estimate_minutes?}`; keys outside it exit 2, and so do `claimed` and `done`, which only `tp epic claim` and `tp epic done` write) to `.tp/epics.json` under its lock, creating an absent file; prints `{file, epics, dropped_keys, revision}` — `epics` the number of epics the file holds after the write and `revision` the file's revision after it (every writer), `dropped_keys` naming by path each key outside the schema the file held and the write did not carry (`[]` when none). A write whose after-state holds a lint error the before-state did not exits 1 naming each one and writes nothing, so a file already holding an error is repaired one write at a time; an id the file holds is a new `duplicate-name` |
| `tp epic add --bulk <ndjson>` | The same, one epic per line, every row or none; a row whose `id` exists replaces that epic in place. Rows may depend on each other in any order, since the lint check runs on the file the whole batch leaves; a refused batch names, after each error, the 1-based payload lines of the epics it names (`--bulk lines 1, 4`) |
| `tp epic set <id> <field>=<value>` | Set one field of epic `<id>` in `.tp/epics.json` under its lock: `title`, `milestone`, `acceptance` and `description` (v1.11.0; empty or whitespace-only unsets it) take the value as written, `tags`, `depends_on`, `live_after` (v1.38.0; a JSON list of `{id, why}`, `[]` unsetting it) and `owner` (v1.23.0; a JSON list of declared handles in order, `[]` unsetting it) take JSON, `root` and `condition` take `true` or `false` (the id is not settable; `condition=true` on an epic a task file binds or a claim holds exits 1); prints `{file, epics, dropped_keys, revision}`. An unknown field or bad JSON exits 2, an absent epic 4; a write whose after-state holds a lint error the before-state did not exits 1 naming it and writes nothing |
| `tp epic set <milestones\|opens_after\|gates\|tag_checks\|owners>=<json>` | Replace that whole top-level object, creating an absent file; the same lint rule applies, so an `owners=` dropping a handle an epic still names exits 1 (`unknown-owner`). `opens_after=` and `milestones=` add `ancestry_changed: [{milestone, lost, gained}]`, each milestone of the old graph whose transitive openers the write changed (`[]` when none, a first write of milestones included); `tp epic milestone add` and `tp epic import` print it too |
| `tp epic set gates.<m>.<threshold\|purpose\|deferrable\|members\|live_holds_on>=<value>` | Edit one gate, creating its entry, carrying its `met` and other fields: `threshold` and `purpose` as written (a whitespace-only `purpose` counts as unset), `deferrable` and `members` a comma list or a JSON array (`["a","b"]`, malformed exits 2), `live_holds_on` (v1.39.0) a condition's id, trimmed; an empty value or `[]` clears (`members` to the implicit list). A milestone no track lists exits 4, an unknown field 2; the same lint rule applies |
| `tp epic remove <id>` | Remove epic `<id>` from `.tp/epics.json` under its lock; prints `{file, epics, dropped_keys, revision}`. An epic another epic depends on, through an edge or an any-of group membership, or names in `live_after` (v1.38.0), exits 1 naming those epics and writes nothing; an absent epic exits 4 |
| `tp epic remove <id> --force` | Also drop the edges into it, the `live_after` entries naming it, and its gate memberships (`members` and `deferrable`), and its any-of groups: a done `<id>` drops each group holding it, an undone one leaves them, a group left with one member becomes a plain edge keeping its `why`, and a group then implied by a plain edge or repeating another group is dropped; an epic a `tag_checks` entry names as provider is refused even so (exit 1, writes nothing) — repoint the check with `tp epic set tag_checks=<json>` first |
| `tp epic rename <old> <new>` | (v1.39.0) Rename epic `<old>` to `<new>` under the graph's lock, in every place the graph stores an id: the epic, `depends_on` edges and any-of members, `live_after` targets, each gate's `members`, `deferrable` and `live_holds_on`, `tag_checks` providers and `forbidden_edges` selectors; then rebind each task file bound to `<old>` (its `epic`; `bound_at` kept). Prints `{file, epics, dropped_keys, revision, renamed: [{from, to}], task_files, mentions}`: `task_files` the files rebound, `mentions` each `{epic?, milestone?, field, to?}` whose text (an epic's `title`, `description`, `acceptance`, an edge's `why`; a gate's `threshold`, `purpose`; a `forbidden_edges[<i>].why`) still names `<old>` as a whole id, reported and never rewritten. A bound file that cannot be rewritten does not stop the others; the graph stays renamed and the command exits 3 (4 when only a lock was held) naming each file left behind with its `tp set --epic <new> --file <path>`. An absent `<old>` exits 4; an empty `<new>`, `<new>` equal to `<old>` or naming an existing epic exits 1; a task file in the repository that cannot be read exits 3 before the graph is written. Review state is not carried: the old id's `--epic` slice is left behind, and a slice holding the epic sees its text changed. Under `TP_UNATTENDED` it exits 2 (`epic-binding`). `--if-revision` guards it |
| `tp epic import <file>` | Replace `.tp/epics.json` with `<file>`, a graph in the file's own shape (keys outside it exit 2), under its lock, creating an absent file; prints `{file, epics, findings, revision}`, `epics` the number of epics written. The payload is written whatever lint errors it holds and they are reported in `findings`; a file that already holds epics exits 1 and writes nothing |
| `… --if-revision <hex>` (every graph writer) | Write only if `.tp/epics.json`'s revision is `<hex>`, else exit 4 and write nothing. A revision is the lowercase hex SHA-256 of the file's bytes, `""` for an absent file, so compute it from the bytes you read; every graph writer prints the revision it left, which feeds the next write's `--if-revision`, and `tp epic lint` prints the one it read |
| `tp epic link <from> <to> <why>` | Add the edge `from -> to` with its `why`, or replace the `why` of that edge when it exists; prints the writers' payload plus `action` (`added` or `replaced`). An absent `<from>` exits 4; an absent `<to>` or an empty `why` is a new lint error (exit 1, writes nothing) |
| `tp epic link <from> --any-of <csv> <why>` | Add the any-of group of the listed members to `<from>` with its `why`, or replace the `why` of the group `<from>` already has with that member set, in any order; a different set is a new group. Prints the writers' payload with `action`. A one-member group, a group beside a plain edge to a member, or a second group with one member set is `any-of-shape` (exit 1, writes nothing) |
| `tp epic unlink <from> <to>` | Remove the edge `from -> to`; prints the writers' payload with `action: removed`. An absent `<from>` or an edge the graph does not hold exits 4 |
| `tp epic unlink <from> --any-of <csv>` | Remove `<from>`'s group with exactly that member set, in any order; no such group exits 4. A plain `unlink` of an id that is only a group member exits 4, its hint naming the group's `unlink --any-of` |
| `tp epic apply <ndjson>` | Apply `add`, `link`, `unlink`, `set` (with `id` an epic field, without one a graph key) and `remove` rows, one JSON object per line, in file order to one graph under one lock, and lint the after-state once: all rows or none; prints the writers' payload with `ancestry_changed`. Only an absent subject (a link's or unlink's `from`, a set's or remove's `id`) or an absent unlinked edge fails at its row (exit 4, `payload line <n>`); every reference inside a row waits for the one lint, which refuses at exit 1 naming each error's payload lines. A malformed row, or an `add` of an id an earlier row removes, exits 2. Row shapes: "One atomic graph write" |
| `tp epic apply <ndjson> --dry-run` | Print the write's own payload (`file`, `epics`, `dropped_keys`, `revision` unchanged, `ancestry_changed`) plus `rows: [{line, op, action}]` and write nothing, refusing as the write would |
| `tp epic milestone add <name> --after <m>` / `--before <m>` | Insert one milestone right after or right before `<m>`, in `<m>`'s track, instead of rewriting every track with `set milestones`; prints the writers' payload with `action: added`. Exactly one of `--after`, `--before` and `--new-track` (else exit 2); an absent `<m>` exits 4; a name a track already holds exits 1 |
| `tp epic milestone add <name> --new-track` | Open a new track holding only `<name>`, creating an absent file |
| `tp epic gate <m>` | Report milestone `<m>`'s gate and write nothing: `{milestone, green, members, deferrable, threshold?, met?, threshold_changed?}`, each member `{id, state, status, live_held_by?}` with `state` `green` when it is done and no `live_after` target of it is undone (v1.39.0: done alone when the gate names a `live_holds_on` condition, echoed as `live_holds_on`), else `red`, `live_held_by` (v1.38.0) naming those targets, and each deferrable epic `{id, status}` apart; `threshold_changed` is true when the threshold differs from the one its met record copied, and the record stands. Exit 0 only when the gate is green, else 1; 3 with no graph file or an unreadable bound file, 4 for a milestone no track lists |
| `tp epic gate <m> --met --evidence "<text or URL>"` | Write the gate's `met: {at, evidence, threshold}`, copying the threshold it was judged against; prints the writers' payload. Refused at exit 1, writing nothing, while a member is not done, a member's `live_after` target is not done (v1.38.0: the release waits for what it goes live after), or the threshold is empty; 4 for a milestone no track lists; `--met` without `--evidence`, or either other flag without `--met`, exits 2. A second `--met` overwrites the record. Under `TP_UNATTENDED` it exits 2 (escalate `gate-met`) |
| `tp epic scope <m>` | Report what milestone `<m>`'s gate pulls in and write nothing: `{fingerprint, milestone, purpose, members, members_implicit, member_count, closure, shrink, outside, deferrable_in_closure, holds_opening, critical_path}` ("Read payloads"). `--compact` prints a strict subset. Exit 0; 3 with no graph file or an unreadable bound file, 4 for a milestone no track lists. Runs under `TP_UNATTENDED` |
| `tp epic done <id> --evidence "<text or URL>"` | Write `done: {at, evidence}` on an epic with no bound file, condition or not; prints the writers' payload. Refused at exit 1, writing nothing, on an epic a task file binds (its status is derived), on a condition whose acceptance is empty, and on a condition one of whose direct dependencies, or (v1.39.0) of the effective members of a gate naming it in `live_holds_on`, has a `live_after` target not done (v1.38.0), naming it; an absent id exits 4; neither or both of `--evidence` and `--undo` exits 2. Under `TP_UNATTENDED` it exits 2, `--undo` too (escalate `epic-done`) |
| `tp epic done <id> --undo` | Remove the epic's done record; with no record it exits 0 and changes nothing |
| `tp epic claim <id> [--by <name>]` | Write `claimed: {at, by}` under the file's lock, `by` defaulting to `$USER`, else `agent`; prints the writers' payload. A claim reserves, so a blocked epic or one in a closed milestone is claimed. Refused at exit 1, writing nothing, when a claim exists (naming its holder), on a condition, a done epic and an epic a task file binds; an absent id exits 4. Not fenced under `TP_UNATTENDED`: an agent reserves its own work |
| `tp epic claim <id> --release` | Remove the epic's claim, on a bound epic too; an unclaimed epic exits 0 and changes nothing; `--by` with it exits 2 |
| `tp epic ready` | List what can start and write nothing: `{ready, claimed, operator: {conditions, gates, threshold_rewrites}}`. `ready` holds the work epics `{id, title, milestone, downstream}` in an open milestone, not done, every direct dependency done and every any-of group with a done member, not moot, with no bound file and no claim, sorted by `downstream.longest_chain`, then `dependents`, then graph order; `downstream` is `{longest_chain, dependents, dependents_open, dependents_by_milestone: [{milestone, dependents}]}` over the not-done work epics depending on it, transitively; `claimed` the ones that would be ready but for their claim, each with `by` and `at`; `operator.conditions` the `actionable` conditions `{id, title, milestone, actionable}`; `operator.gates` each `{milestone, threshold}` whose members are done and whose threshold is written, not a placeholder, and has no met record; `operator.threshold_rewrites` each unmet gate whose threshold is a placeholder, done members or not, once, `{milestone, threshold, command}` with `command` `tp epic set gates.<m>.threshold=<threshold>`. The placeholder pattern is `.tp/config.json`'s `epic.threshold_placeholder` or the default; one that cannot be read or does not compile prints a warning naming the key and falls back to the default (here, in `tp epic status` and in `tp epic export`; only `tp validate`'s project check refuses it). An epic whose milestone is in no track is never listed. `--compact` leaves `dependents_by_milestone` out. Exit 0; 3 with no graph file or an unreadable bound file |
| `tp epic ready --all` | The same with the open-milestone rule lifted; `operator.conditions` lists every not-done condition of a tracked milestone that is not moot, each with `actionable` `true` or `false`, and `not_actionable` (`milestone`, `dependencies`, `live_held`, `dependents`, `deferrable`: every reason that holds, in that order) on each `false` one |
| `tp epic ready --owner <h>` / `--unowned` | The same kept to the `ready`, `claimed` and `operator.conditions` entries whose `owner` names `<h>` (`--owner` repeats), or with `--unowned` names no declared handle (an epic naming only handles `owners` does not declare included, so some filter always shows it); given together they are a union. Every entry carries `owner`, its handles in the order written, when the graph declares `owners` and the epic names one. `operator.gates` and `operator.threshold_rewrites` belong to milestones and are never filtered. A handle `owners` does not declare exits 2 |
| `tp epic status` | Report each tracked milestone, in track order, and write nothing: `{critical_path: {by_count}, milestones: [{milestone, open, opens_after, waiting_on, counts, share_done, gate, ready, claimed, blocked, live_held, operator, critical_path, throughput, rollup}]}`. `live_held` (v1.38.0) lists the milestone's epics with a `live_after` target not done, `{id, by}` in graph order, `[]` when none; such an epic is never blocked by it. The top-level `critical_path` is the longest chain of not-done epics in the whole graph, in work order, never ending at an epic `deferrable` in its milestone's gate; `opens_after` is the milestone's effective list (defaults applied), `waiting_on` those of it not open or not green. `counts` holds every derived status over work epics plus `conditions_done`, and `share_done` is done over work epics; `gate` is `tp epic gate`'s payload; `ready` and `operator` are `tp epic ready`'s lists for the milestone; `claimed` every epic whose status is `claimed`, with `by` and `at`; `blocked` each not-done epic, less those `deferrable` in the milestone's gate, with `blocked_by`, its dependencies not done, and `held_by`, the conditions among them, `blocked_by_any_of`, one member list per unsatisfied any-of group, and `held_by_any_of`, those of conditions alone, and on a condition `not_actionable`, or `moot: true` on a moot one; `critical_path` `{by_count, by_estimate: {chain, estimate_minutes}}`, `chain` null when an epic on a chain has no estimate, each chain going through a group's member with the shortest remaining chain (the lightest for `by_estimate`) and never through a moot epic; `throughput` `[{week, done}]`; `rollup` `[{epic, estimate_minutes, actual_minutes, tracked, estimate_total}]`, `estimate_total` over every task of the bound files. `--compact` leaves out each milestone's `critical_path` (the top-level one stays), `throughput` and `rollup`, and each ready item's `dependents_by_milestone`; so under `--milestone <m> --compact` the only `critical_path` left is the top-level one, which is always graph-wide, not `<m>`'s — read `<m>`'s chain without `--compact`. Exit 0; 3 with no graph file or an unreadable bound file |
| `tp epic status --milestone <m>` | The same for one milestone; one no track lists exits 4, naming the milestones the tracks hold; with `--open`, a closed one exits 4 naming what it waits on |
| `tp epic status --open` | The same for the open milestones only; the top-level `critical_path` is unchanged |
| `tp epic status --owner <h>` / `--unowned` | The same with each milestone's `ready`, `claimed`, `blocked` and `operator.conditions` kept to the entries `tp epic ready --owner` keeps; `counts`, `share_done`, `gate`, the gate waits and every `critical_path` describe the milestone and stay whole |
| `tp epic review --milestone <m>` / `tp epic review --epic <id>` | Emit a graph review round over one slice of `.tp/epics.json`: the milestone's epics plus its gate unit (every milestone has one: members, deferrable, threshold and effective `opens_after`) and, while the gate has a threshold or a purpose, its `scope:<m>` unit, or the one epic, each asked unit's block followed by the blocks of its neighbours as context. One prompt per graph role (`.tp/epic-reviewers/` when populated, else the four built-ins), each asked only the units of the kinds its `units` key lists (default epics and gates) and skipped as `no-units` with none; prints `{state_dir, round, units, context, mechanical_checks, mechanized_classes, prompts, next_action}`, each prompt `{role, prompt_bytes, prompt, output_path}` with `prompt_bytes` its byte length (v1.11.0), and writes the round's unit-hash snapshot under `state_dir`. An asked epic's block carries its `description` in full (v1.11.0); a context epic's never does. Every error-severity lint rule runs over the whole file as `mechanical_checks` and its slug is in `mechanized_classes`, withheld from the prompts; a failing check does not refuse the emission. Neither flag or both exits 2 and writes nothing; an absent epic or milestone exits 4 |
| `tp epic review --epics <ids>` | The same over a set of epics: exactly those, in file order, plus the gate unit of each milestone whose every epic is listed. `<ids>` is comma-separated CSV (quote an id that holds a comma) and the flag may repeat; an empty list exits 2 and an absent id 4. An unnamed set's state is keyed by its sorted ids, so a different set is a different slice, and `--epics x` is not `--epic x`. Exactly one of `--milestone`, `--epic` and `--epics` is required |
| `tp epic review --epics <ids> --name <name>` | Key the set's state by `<name>` instead: a set that grows between rounds keeps its round counter, cap and decisions, and carries every unit whose hash did not change. `--name` without `--epics` exits 2 |
| `tp epic review <slice> --role <name>` | Emit only that role's prompt, with `tp review --role`'s three name classes: an emitted role keeps its prompt, a recognised one emits none, an unknown one exits 2 |
| `tp epic review <slice>` re-emitted | Re-emitting an unrecorded round is idempotent while its emission is unchanged (v1.10.0); if it changed — units added, removed or changed, purposes, roles added or removed or their files edited, compared over the whole panel whatever `--role` names — it exits 3 naming the round and what changed, and the hint names the two ways forward: record the round as emitted with `--record-inbox`, or, as the operator's decision, discard it with `--discard`, then emit again. Closing work in between is no change. While a round is emitted and unrecorded, `--resolve`/`--resolve-all` exit 3 with the same two ways forward and write nothing: that round was built from the last recorded round's dispositions; a batch emission freezes each slice so. An emission whose last recorded round left a row with no resolution on a unit the slice no longer holds (an epic deleted or moved out) or no role reads exits 4 naming the rows; a row resolved `fixed` there passes. `--force` only re-resolves, beside `--resolve`/`--resolve-all`; anywhere else it exits 2 and names `--discard` |
| `tp epic review <slice> --discard` | Remove the slice's unrecorded emission (v1.10.0): its snapshot and exactly the role files it named (stored relative to the repository root), emitting nothing, so frozen dispositions can change before the round is emitted again; prints `{state_dir, round, files_removed, next_action}` and says on stderr what it discarded. The operator's decision: under `TP_UNATTENDED` it exits 2 (escalate `discard-emission`). No unrecorded emission exits 4 and writes nothing; a snapshot from before v1.10.0, which stored no paths, has its round's inbox files removed by name. One slice and one call: beside a batch flag or `--record`, `--record-inbox`, `--resolve`, `--resolve-all`, `--status`, `--check`, `--history`, `--of-epic`, `--report`, `--grant-round`, `--role` or `--force` it exits 2 |
| `tp epic review <slice> --record <ndjson>` | Record a findings file as the slice's next round under `state_dir`; prints `{state_dir, round, findings, next_action}`. Every row carries the four required keys (`severity`, `finding`, `location`, `evidence`), and `location` is `epic:<id>` for a unit of the slice or `gate:<m>` for its gate unit; a row breaking either refuses the whole file at exit 1, naming every offending line, and records no round. An empty file records a round with no findings, except over a round whose emission named role files (v1.10.0): that exits 3, since it would record roles that never ran as having found nothing — record it with `--record-inbox`, which proves they ran, or discard it with `--discard`; an empty file stays allowed with no emission, an empty panel or a snapshot from before v1.10.0. Under `TP_UNATTENDED` it exits 2 and writes nothing |
| `tp epic review <slice> --record-inbox` | Record the in-flight round from the files its emission named (v1.10.0), one per role of the panel the snapshot stores, read in panel order through the reader the review merge applies to a run's role parts; each row is stamped with its file's `role`, so `open_by_role` counts no inbox row `unattributed`. A role whose file is missing exits 3 naming it (a role that found nothing writes an empty file), as does a round not emitted or emitted before v1.10.0 (re-emit it); a row naming another role, a line the reader skips, or `--record`'s row rules refuse at exit 1. Prints `--record`'s payload; beside `--record` it exits 2; under `TP_UNATTENDED` it exits 2 and writes nothing |
| `tp epic review <slice> --status` | Print the slice's loop status: `{state_dir, round, consecutive_clean, converged, done, done_by, stale, stale_units, purpose_stale_units, asked_block_bytes, in_flight_round, mechanical_checks, converge_on, open, open_by_role, grantable, max_rounds, grants_spent, next_action}`, `open` the last round's still-open findings by severity (`critical`, `high`, `medium`, `low`), so a slice done under `converge_on: blocking` shows the medium and low findings it left open, and `open_by_role` the same findings counted by role (a finding naming none under `unattributed`), summing to the same total. `stale_units` names each unit (`epic:<id>`, `gate:<m>`, `scope:<m>`) whose hash differs from the last recorded round's, in slice order (`[]` when none), and `purpose_stale_units` each other unit a purpose role is asked again because its milestone's purpose changed; `max_rounds` is the resolved cap (null when uncapped) and `grants_spent` the recorded rounds past it; `asked_block_bytes` (v1.11.0) is the bytes of the blocks of the units a round would ask now, a proxy for its prompt size before anything is emitted. Convergence and the cap resolve `review_clean_rounds`, `review_converge_on` and `review_max_rounds` from the project layer over the built-in default, with no task file layer. `stale` is true while a unit's hash differs from the last recorded round's or `purpose_stale_units` is not empty, and a stale slice is neither converged nor done, at the cap too. A reached cap (`review_max_rounds` rounds recorded, not converged) refuses emission and `--record` with exit 4 and `tp review`'s escalation hint. `grantable` is true on a slice at its cap that is stale, and its `next_action` names `--grant-round` before the project cap |
| `tp epic review <slice> --grant-round` | The operator's grant of one round past `review_max_rounds` to a stale slice (v1.7.0): the slice then emits and records that round with the ordinary carry, and recording it spends the grant; prints `{state_dir, round, next_action}` and writes `grant.json` in `state_dir`. A slice below its cap, unchanged since its last round, done, or already granted exits 4 and writes nothing; one slice at a time, and beside another mode or a batch flag (`--milestones`, `--all`, `--report`) it exits 2. Under `TP_UNATTENDED` it exits 2 (escalate `grant-round`) |
| `tp epic review <slice> --status --check` | Exit 0 only when the loop is `done` — converged, or at the cap with every finding of the last round dispositioned — and every mechanical check passes; else exit 1 |
| `tp epic review <slice> --history` | Print the slice's history and write nothing: `{state_dir, rounds, current}`, each recorded round `{round, findings_by_role, diff_from, diff}` with its difference from the round before, and `current` the difference from the last round to the graph as it now stands. A difference lists `units_added`, `units_removed`, `units_changed`, `edges_added`, `edges_removed`, `whys_changed` (both texts), `fields_changed`, `hashes_only` (true for a round snapshotted before blocks were kept, which carries no edge, why or field text) and its `unchanged` context, which `--compact` drops. Runs under `TP_UNATTENDED`; a slice with no state directory exits 3 |
| `tp epic review <slice> --history --from <a> --to <b>` | The same narrowed to rounds `a` and `b`, `b` diffed from `a`, with no `current`; a round the slice did not record exits 4, and `--from` or `--to` alone, or without `--history`, exits 2 |
| `tp epic review --history --of-epic <id>` | Print one epic's graph history across every slice and write nothing: `{epic, slices, message?}`, each slice `{state_dir, key, rounds}` whose recorded rounds' snapshots hold the epic, each round `{round, edges: [{to, why}], hashes_only}` with the epic's edges and whys as that snapshot holds them. An epic no recorded round holds prints `slices: []` and a `message` saying so, at exit 0. It names no slice and takes no other flag of the command (exit 2), and runs under `TP_UNATTENDED` |
| `tp epic review <slice> --resolve <0-based index>[,<index>...] <disposition> [evidence]` | Disposition the listed findings of the slice's last recorded round in place, as `tp review --resolve` does a findings file; prints `{state_dir, round, index, status, next_action}`, `indices` in place of `index` when several are listed. `wontfix` and `duplicate` need evidence; `--status` reads the disposition, so a round whose blocking findings are all resolved away counts clean. Every index is checked before any row is written: one out of range or named twice exits 2, one already resolved exits 1 unless `--force`, and either changes no row; no recorded round exits 3, and so does a next round emitted and not yet recorded, which was built from these dispositions (record it with `--record-inbox`, or discard it) |
| `tp epic review <slice> --resolve-all <disposition> [evidence]` | Disposition every unresolved finding of the slice's last recorded round (every finding under `--force`); prints `{state_dir, round, resolved_count, skipped_count, status, next_action}` |
| `tp epic review --milestones <m,m,...>` / `tp epic review --all` | Emit each milestone slice's round in one payload (v1.7.0): `{slices: [<emission>...], skipped: [{key, reason}]}`, each emission as a one-slice call prints it plus its slice's `key`, the one `--status --all` prints, and `key` as `key.json` records it. `--all` emits every milestone the tracks hold. The graph is read once and every slice prepared before any slice writes state; a slice that is done, at its cap, fails to prepare (a milestone no track lists), or whose unrecorded emission changed (`emission-changed`, naming the slice's `--discard`; a batch never discards) is listed under `skipped` with its reason, and the rest still emit; `--role` applies to each. The two flags together, either beside `--milestone`/`--epic`/`--epics`/`--name`, or beside `--record`, `--record-inbox`, `--resolve`, `--resolve-all`, `--force` or `--discard` exits 2: record, resolve and grant one slice at a time |
| `tp epic review --milestones <m,m,...> --status` / `tp epic review --all --status` | One row per slice, `{slices: [{key, round, state, stale_units, purpose_stale_units, asked_block_bytes, open, open_by_role, grantable, max_rounds, grants_spent, next_action}]}`, the added keys as `--status` prints them: each listed milestone, or under `--all` every slice directory under `.tp/epic-review/` (milestone slices in track order, then the rest in directory name order), `state` as `tp epic export` names it. A slice whose key is unknown or names what the graph no longer holds gets a row graded without staleness, its `next_action` naming the state directory as safe to delete when the slice is done. With `--check` it exits 0 only when every slice's own `--status --check` would, a done legacy slice counting as done |
| `tp epic review --report --all` / `tp epic review --report --milestones <m,m,...>` | List each finding class the recorded rounds carry (v1.7.0): `{classes: [{class, epics, slices: [{key, rounds}]}]}`, `epics` the distinct epics its rows name — one epic though two overlapping slices raised it — the class on the most epics first. It suggests no mechanisation: a lint rule or a `direct` tag check is the operator's. Without `--all` or `--milestones`, or beside `--status`, `--check` or `--role`, it exits 2 |

### Found requests and the queue (v1.31.0)
Every `tp found` form exits 2 on a refusal and writes nothing, and 3 when no task file resolves or the request store or queue cannot be written. The model behind them is [Found Tasks](#found-tasks-v1310).

| Command | Contract |
|---------|---------|
| `tp found add --location <file:line> --reproduction <cmd> (--expected <text> --observed <text> \| --question <text> [--alternative <text>]...) [--blocks [--task <id>]] [--audit-row <role:item_id>]` | Record one request in the cycle's request store and change no task; prints the request's id (`F<n>`). Exit 2 without a location, without a reproduction, or with neither all four Fix fields nor a question; `--blocks` without a `wip` task the caller works (an implement unit's own, or `--task`); `--audit-row` outside an audit-role unit's in-flight round or on an item that round asked the role |
| `tp found apply` | Apply every recorded, unapplied request under the task-file lock: dedup, attach, open found tasks within `found_max`, queue the rest, place them. Prints `{found_tasks, found_max}` (the count the cap is measured against, and the cap) plus, only when non-empty, `opened`, `attached`, `queued` (`{request, entry}`), `undecided`, `reopened` and `duplicates` (`{request, kept}`). A request filed by an audit unit waits until its round is recorded |
| `tp found decide <requests>` | Print a decision unit's brief: the named requests (1 to 5, comma-separated or as separate arguments), an answered one listed as answered, and the three answers. More than 5, or an unknown request, exits 2 |
| `tp found answer <request> <task\|conforms\|human> [--location --reproduction --expected --observed --cite <file> --quote <text>]` | Record one answer to an undecided request. Exit 2, the request staying undecided, on an unknown or not undecided request, a `task` without the Fix fields, a `--cite` outside the spec, a `CLAUDE.md`, `CONVENTIONS.md` or `REFERENCE.md`, or a `--quote` the cited file does not hold (whitespace runs collapsed) |
| `tp found handback <id> <why>` | Close a found task as `done` with `handed_back: true` and reason `Handed back: <why>`, and append an open queue entry holding its request; every task not done that depends on it waits on that entry. Prints `{handed_back, entry, finders}`. A task without `origin` exits 2 |
| `tp found settle --task <entry>... --reject <entry>=<reason>... [--expected <entry>=<text>] [--observed <entry>=<text>]` | The person settles open queue entries in one batch, all or nothing. Exit 2 on an unknown, non-open or twice-named entry, a rejection without a reason, or a `--task` entry with no expected and observed behaviour; under `tp run` every unit kind, `decompose` included, exits 2 |

### Data and global flags
| Command | Contract |
|---------|---------|
| `tp init spec.md` | Create the task file shell (also writes `.tp/.gitignore`, which covers `.tp/locks/` and the run artifacts) |
| `tp init spec.md --epic <id>` | The same, bound to an epic of `.tp/epics.json`; refused like `tp set --epic` (exit 1), and then no file is created; under `TP_UNATTENDED` it exits 2 (escalate `epic-binding`) |
| `tp init --eject-roles [--domain <name>] [--force]` | Write the default role corpus into `.tp/reviewers` and `.tp/auditors` |
| `tp init --eject-roles --graph [--force]` | Write only the built-in graph-review roles (`dod-satisfiability`, `why-auditor`, `phase-economist`, `gate-scope`) into `.tp/epic-reviewers`; `.tp/reviewers` and `.tp/auditors` are untouched |
| `tp init spec.md --quality-gate "<cmd>"` | Write a task-file-level `quality_gate` override (otherwise the project default in `.tp/config.json` applies) |
| `tp add <json>` | Add task (`--stdin` for piped input); entry rules reject missing id/title/acceptance/anchor/`estimate_minutes` and unknown deps (exit 1) |
| `tp import file.json` | Import + validate (`--force` to overwrite + relax atomicity) |
| `tp import tasks.json --spec spec.md` | Import bare JSON array (auto-wraps into a TaskFile) |
| `tp use <file>` / `--clear` / bare | Set / clear / show the active task file (`.tp/local.json`). Every task-file write reports the `file` it wrote; a write the pointer resolved while another task file is in reach prints a notice |
| `--file <path>` | Explicit task file path. Its project config (`.tp/`) is the one found from the task file's own directory (v1.12.0), and work in the tree — `done`, `close`, `commit`, `import`, `review`, `audit`, `run`, registered checks — exits 3 naming the directory to run from when that task file belongs to another project, as does every other tree mode (the dry-run of `run`, the verify and record modes of `review`); modes that read only the task file and its state (`status`, `show`, `plan`, `resume`, the status modes of `run` and `review`, ...) still work from outside |
| `--compact` / `--no-compact` | Minimal JSON (~40% smaller) / force full output |

`-o`/`--output` belongs to `--merge` alone. On any other mode both `tp review` and `tp audit`
reject it with exit 2 rather than accepting it and writing nothing there (v0.32.0); the payload
goes to stdout, so redirect it. `--merge … -o -` sends the merged rows to stdout and the summary to
stderr (v1.7.0).

## Advisories an agent can see (v0.32.0)

tp writes two kinds of message to stderr. **Progress narration** travels `output.Info`, which is
silent whenever stdout is not a terminal — an agent driving tp never sees it, and loses nothing,
because the JSON payload already carries the same facts. **Advisories that say an instruction was
ignored or content was dropped** travel `output.Notice`: still stderr, still suppressed by
`--quiet`, but **not** suppressed in JSON mode. That covers `matches no active role`, a git probe
that failed, an unreadable spec excerpt or `CLAUDE.md`, a file list truncated to the cap, a missing
prior round, and the malformed rows `--record` skipped.

The distinction matters most for `enabled: false`: a mistyped role id would otherwise be
indistinguishable from an applied deactivation, and the run would silently pay the sub-agent round
the flag exists to save. Parse stdout as JSON and read stderr separately — the two are never mixed.

## Acceptance Criteria Format

tp counts acceptance criteria for closure verification and atomicity checking:

| Form | Example | Counted as |
|------|---------|------------|
| Prose | `"Model exists. Migration runs; tests pass."` | split on `. ` and `; ` — 3 |
| Bullet list | `"Setup.\n- Model exists; with a note\n- Migration runs"` | one per column-0 `- ` line, never re-split, plus one for any prose before the first bullet — 3 |
| JSON array | `["Model exists", "Migration runs"]` | one per element (stored joined with `\n- `) — 2 |

A non-bullet line after a bullet continues that bullet. `tp add` and `tp import` report the count per task as `criteria: {"<id>": N}`.

**Max 3 criteria per task.** If exceeded, `tp validate` warns with a split hint:
```
task X: acceptance has 6 criteria (max 3); hint: split into ~2 tasks by concern
```

## JSON Field Aliases

- `deps` is accepted as an alias for `depends_on` in task JSON (import, add)
- `estimation_minutes` is accepted as an alias for `estimate_minutes`
- `acceptance` can be a string or `["item1", "item2"]` (array joined with `\n- `)

## NDJSON Result Format

One line per task:
```
{"id":"task-id","reason":"- criterion 1 evidence\n- criterion 2 evidence","started_at":"2026-04-01T13:00:00Z","commit":"abc123"}
```

- `id` and `reason`: required. For N ≥ 2 acceptance criteria, `reason` must contain ≥ N lines each starting with `- ` (the `\n` in the string is literal). An optional trailing line beginning `Out of scope:` is accepted, preserved verbatim in `closed_reason`, and surfaced by `tp report` — the home for a problem found outside the task's acceptance (the scope fence forbids fixing it; record it instead).
- `skip_gate`: optional string; when non-empty, that entry closes with `gate_skipped_reason` recorded and does not require the gate to pass (needs user approval). Present-but-empty fails the entry.
- `started_at`: ISO 8601 timestamp when you began the task (optional, enables `tp report`).
- `commit`: a git commit SHA, or an array of them (optional). `commit_shas` is accepted too; a row naming both fails and the other rows still close. A row that does not parse is reported by its line number.
- `gate_passed`: gate-less projects only; the gate now runs automatically once per batch invocation.

The batch gate runs once before any entry is processed, iff at least one surviving entry does not carry `skip_gate`. On gate failure, `skip_gate` entries still close and every other entry fails.

## Task File Discovery

Priority: `--file` flag > `TP_FILE` env var > `.tp/local.json` active pointer > auto-detect (current dir, then one level of subdirs). The legacy `.tp-active` marker was removed in v0.25.0.

An explicit `--file`/`TP_FILE` path that cannot be opened exits 3 naming that path (`task file not found: <path>`, `TP_FILE task file not found: <path>` for the env var) from every command, `tp add` and `tp resume` included (v1.2.2). The `no task file found. Use --spec to create one, or run tp init first` advice belongs to a genuine auto-detect miss, where no path was named.

Every task-file write reports the file it wrote as `file`, relative to the directory the command ran in. A write the pointer resolved while another task file is in reach (the cwd, its subdirectories, the file's own directory) prints one stderr notice naming the file, the pointer and the candidates; `tp init` and `tp import` warn when the pointer names another existing task file, and leave it where it is.

Set active task file persistently:
```bash
tp use spec/project.tasks.json  # writes the active pointer to .tp/local.json (git-ignored)
tp use --clear                  # clear the active pointer
tp use                          # show current active file (reports dangling_active if the target is gone)
```

Or set `TP_FILE` for session-level override:
```bash
export TP_FILE=spec/project.tasks.json
```

## Reset-Native Workflow (v0.28.0)

### `tp resume [spec]` — resume oracle (read-only)

Resolves the task file by the discovery order (a spec argument wins and uses its adjacent `<base>.tasks.json`; an absent adjacent file → empty task set); exits 3 when neither a task file nor a spec argument is found. Emits JSON when piped. Output:

| Field | Meaning |
|-------|---------|
| `phase` | `review` / `decompose` / `implement` / `audit` / `release` (task-first: an open task is `implement` even when the spec is stale) |
| `spec` | resolved spec path, relative to the repository root (v1.8.0; absolute outside a git repository). Every spec path resume prints — `next_action`'s `command`, `brief_command` and `summary`, each `next_units[].brief_command`, a blocker's `message` and `data.spec` — takes the same form, and so do `tp export`'s embedded `resume` and `tp export --list`'s `next_step` and `escalations` |
| `changes` | byte-sorted repo-root-relative uncommitted paths **not** on the keep-list |
| `kept` | byte-sorted `{path, reason}` — uncommitted paths matched by the keep-list |
| `bookkeeping` | `[]` of `{path, kind, ref}` — tp-owned dirty files that need committing (§5.2). `kind` ∈ `closure` (the task file; `ref` = task id) / `round` (a `.tp-review/` round or snapshot file; `ref` = round number) / `config` (any other dirty `.tp/` state; `ref` = basename). Reported separately from `changes` and never an `unexplained-changes` blocker. Under `commit_strategy: hc` a close legitimately leaves these modified |
| `guidance` | one-line implement-phase note (run each unit in a fresh subagent/context); absent outside `implement`. v1.24.0 appends what the next unit's wip task is `waiting` on, and, when the effective `run_max_parallel` is above 1 and the remaining tasks form one chain, that only a chain of N tasks remains |
| `plugin_stale` | v1.24.0: one line naming a tp plugin older than this released binary, with the remedy (`claude plugin update tp@tp`, then a new session); absent otherwise. Read from `$CLAUDE_PLUGIN_ROOT`, which the plugin's `SessionStart` hook sets and an agent's own shell does not, so it shows at session start and at compaction. Silent for a dev, pseudo-version or `+dirty` build, a manifest it cannot read, and a plugin not named `tp` |
| `next_action` | `{command, brief_command, summary, payload}`; `command` is null for `release`, and for `decompose` while the resolved workflow registers no check — with at least one registered, the decompose action carries the read-only `tp review <spec> --status --check` in **both** `command` and `brief_command` and its summary names that gate ahead of decomposing. `brief_command` names the command that produces the brief for this phase. Payload: review/audit `{round, unresolved_findings}` (round = recorded+1, 0 unresolved on round 1; `unresolved_findings` counts the last round's open findings — every review row and every non-`PASS` audit row not resolved `wontfix`/`duplicate` with evidence, so a `fixed` row still counts), implement `{task: {id}|null, wip}` (plus `agent_held` when agent spawns hold every task that could run, v1.29.4), `{action:"record-round", round:N}` when a snapshot exists without its recorded round, decompose `{unit: {id, kind}}`, release `{}`. While an escalate blocker stands and `next_units` is empty, `summary` is the first escalate blocker's message, `command` and `brief_command` are null, and `payload` drops its step preview (`task`/`wip`, `round`/`action`) but keeps `unresolved_findings` |
| `blockers` | `{code, class, message, data}` in fixed code order |
| `next_units` (v0.35.0) | ordered `[]` of `{kind, id, brief_command}` — the units a driver should execute **now**. `[]` when the phase is blocked, awaiting an operator decision, or `release`. Concurrency is not repeated per entry: it is fixed per kind (see [Unattended Run](#unattended-run-v0350)) |
| `round` (v0.35.0) | the round `next_units` belongs to — the round being collected for role units, the round just recorded for the resolve/fix kinds — and `null` outside a round-based phase |
| `last_failure` (v0.35.0) | `{unit_kind, unit_id, phase, exit_code, summary, at}` from `.tp/last_failure-<key>.json`, or `null`. Advisory: it never changes which unit runs next |
| `found_queue` (v1.31.0) | `{open, holds}`: the open entries of the spec's queue and the open tasks they hold out of the ready set, each counted once; absent when no entry is open, kept under `--compact`. The terminal line reads `queue: N open entries hold M tasks`. It changes neither `phase` nor `next_units`: an entry holding no finder reads as if it were not there ([Found Tasks](#found-tasks-v1310)) |

`next_units`, `round` and `phase` are the whole machine surface — a driver parses those three and nothing else. `next_action` stays the human-facing summary, and its `command`/`brief_command`/`payload` render `next_units[0]` when the array is non-empty. `tp brief` surfaces `last_failure` too, so a fresh unit sees the wall the previous attempt hit.

The commands those paths name run from any directory of the repository: a spec argument that `tp review` (an emission, `--record`, `--status`), `tp audit`, `tp resume` or `tp run` cannot find from the working directory is resolved against the repository root (v1.8.0). A path found from the working directory keeps that meaning.

`--compact` drops `next_action.summary`, each `kept[].reason`, and each `blockers[].message`; keeps every `data` plus `bookkeeping`, `guidance`, `plugin_stale` and `next_units` (all decision-critical — §8.4). Under an escalate blocker a `--compact` reader therefore reads `blockers[].code` and `data`.

Blocker vocabulary (fixed order): `unexplained-changes` (**agent-clearable**, `{count}`), `no-ready-task` (escalate, `{blocked_by}`), `epic-blocked` (escalate, `{epic, blocked_by_epics}`; v1.5.0: the bound file's epic has a dependency not done and no task is `wip`, so no implement unit is offered; v1.6.0: when every such dependency is a condition, data adds `operator: {decision: "epic-done", commands}` and the message names the operator's `tp epic done <c> --evidence <evidence>`; v1.7.0: an unsatisfied any-of group blocks too, data adds `blocked_by_any_of`, one member list per group, the message names it `one of {A, B}`, and `operator` adds `choices`, the group's records as alternatives, see the epic block below), `review-carried-blocking` (escalate, `{count, rows, commands, operator}`; v1.16.0: in the review phase, the carried set holds a blocking row recorded before the latest round that is unresolved — one the roles are told not to re-report, so no further round clears it and `next_units` is empty — or, at the cap, fixed and unverified; below the cap a fix waits for the next round, which `next_units` offers, so it raises no blocker. The message is next_action's carried clause; `rows` lists the first 5 as `carried_blocking_rows` does; as `spec-stale` does, `commands` is what clears it — the first unresolved row's `tp review <file> --resolve <index> fixed|wontfix|duplicate "<evidence>"`, `wontfix|duplicate` at the cap — and `operator` the decision past it, `{decision: "rewrite-past-blocking", commands: ["tp review <spec> --rewritten \"<evidence>\""]}`; with only fixes awaiting a round at the cap, `commands` is empty and `operator` is `{decision: "raise-review-cap", commands: ["tp review <spec>", "tp review <spec> --record-inbox"]}`. It comes before the budget blocker, so next_action's summary names it, and when the latest round is fully dispositioned the budget blocker's message points at it; see Review convergence), `review-budget-exhausted` / `audit-budget-exhausted` (escalate, `{cap, blocking_fixed_at_cap}`; fires when the cap is reached and the loop is not done, never under cap 0; v1.18.0: the audit one adds `carried_blocking`, and with the latest round dispositioned its message is the audit carried clause and its data adds `rows`, `commands` (the first row's acceptance) and `operator: {decision: "raise-audit-cap", commands}`, see Audit convergence), `spec-stale` (escalate, `{spec, commands}`; `commands` is, in order, what clears it, and the message says the same: `tp review <spec>`, then `tp review <spec> --record-inbox`. v1.14.0: with a review round in flight, data adds `in_flight_round` and `commands` starts with `tp review <spec> --record-inbox`, since a new emission is refused (exit 3) while the round's snapshot differs from the spec; over the old text a round over the new one follows, and `operator: {decision: "discard-emission", commands: ["tp review <spec> --force", "tp review <spec> --record-inbox"]}` names the discard as the operator's decision; over the current text the record alone clears it. An emission the review cap refuses (exit 4) is never a command: with no round in flight and the cap spent, `commands` is empty and `operator: {decision: "raise-review-cap", commands: ["tp review <spec>", "tp review <spec> --record-inbox"]}` names it, and the message names the other way forward as well (v1.32.0): revert the change to the text the last round read and record the decision in `<spec dir>/<base>-measurements.md`; when recording the round in flight over the old text reaches the cap, `commands` is that record alone. A `--rewritten` epoch never clears `spec-stale`).

### `commit_strategy` — `builtin` / `auto` / `hc`

Resolves task override > `.tp/config.json` > built-in default `auto`. A present unrecognized value → `builtin` (with a stderr warning); an absent value → `auto`. Neither writer stores one: `tp init --commit-strategy` refuses it with exit 2 and `tp set --workflow --project commit_strategy=` with exit 1, both naming the valid values, so an unrecognized value only reaches a file edited by hand.

Under effective `hc`, `tp commit`, `tp done --auto-commit`, a bare `tp done`, and `tp close` are rejected with exit 2 and the hint `commit_strategy is hc: commit with hc, then tp done --commit <sha>`. A `tp done --batch` row with neither `commit_shas` nor `covered_by` is a failed row. No commit-strategy path returns exit 4.

Under `builtin`, `tp commit <id> [reason]` writes a conventional commit message carrying the task metadata:

```
feat(auth-model): Create User model

Model and migration created

Task: auth-model
Acceptance: Model exists. Migration runs.
```

`tp config` adds top-level `commit_strategy_effective` (`builtin`/`hc`); `tp config --resolved` reports `commit_strategy` as `{value, source}` with the resolved name.

`commit_shas` (`[]string`, canonical) records the ordered commits; `commit_sha` mirrors `commit_shas[0]` for pre-0.28.0 readers. It is a managed field (`tp set` rejects it; `tp reopen` clears it alongside `commit_sha`, `gate_passed_at`, `gate_skipped_reason`). A `--covered-by` close records neither.

**`commit_files` / `commit_files_total` (v0.30.0).** On a close that records commits (`tp commit`, `tp done --auto-commit`/`--commit`/`--batch`), tp resolves each sha's changed paths (added/modified/deleted/renamed-new) into `commit_files` — a managed, deduplicated, lexical-sorted array capped at 50 paths; `commit_files_total` records the true count when the set is larger. Both are managed (`tp set` rejects; `tp reopen` clears). A `--covered-by` close records none. When git is unavailable or a sha cannot be resolved, the field is omitted.

**`task_audit_owed` (v1.22.0).** Every close (`tp done`, single, multi-id or `--batch`, and `tp close`) stamps the task with a copy of the resolved `task_audit_roles` — the code audit the task owes; omitted when the list is empty. Managed: `tp set` rejects it, `tp add` and `tp import` refuse a task carrying it (exit 1), `tp validate` reports it on a task that is not done, and `tp reopen` clears it.

**`waiting` (v1.24.0).** Free text saying what a task waits on: `tp set <id> waiting="<what>"`, and `waiting=""` unsets it. On a `wip` task it marks a parked claim (a background job, a person) and blocks nothing: when the task is the next implement unit, `tp resume`'s `guidance` names it, so after a reset a parked claim does not read as an abandoned one. On an `open` task (v1.29.0) it is a hold, a gate that is not a task: `tp ready`, `tp next`, `tp brief`, `tp claim --all-ready` and `tp run`'s pick skip the task, `tp show` gives it `is_ready: false`, `tp status` counts it under `held` (a held task with an undone dependency counts as `blocked`), `tp export` gives it state `held`, and when no task is ready `tp resume`'s `no-ready-task` blocker names each held task with its reason. A gate that is a task stays a `depends_on`. Every close, every claim and every path back to `open` clear it (`tp unclaim`, `tp reopen`, `tp run`'s release and solo reopen), so a stale value never hides a task. It must be one line of at most 200 bytes. On a `done` task, or past that limit, `tp validate` reports it, so `tp set`, `tp add` and `tp import` refuse it. A unit's brief does not carry it.

**`conflict_branch`.** The branch whose commits did not apply: the unit branch (`tp-unit/<cycle tag>/<run id>/<id>`) when `tp run` integrated them, or the worktree agent's branch when `tp land` picked them. Managed: `tp run` and `tp land` set it on the solo reopen after a conflicting pick, a later reopen that names no branch (a failed gate) keeps it, and every close clears it; `tp set` rejects it. Beside it the reopen records `conflict_sha`, the branch's tip at that moment, managed the same way. While it is set the branch outlives the run, `tp land` never prunes it (once the task lands and the close has cleared both, `tp land` prunes it only while it still stands at `conflict_sha` and the land carries its commits; a task file from before `conflict_sha` keeps the branch), and the task's brief carries it as `task.conflict_branch` plus an "Earlier work" section: bring the branch onto the current one (`git cherry-pick HEAD..<branch>`; a merge commit is refused by `tp land`'s pick), resolve the conflicts, re-run its tests and close as usual.

**`claimed_by` (v1.29.0).** `{session, spawn, token, retired}` on a task claimed for an agent spawn: `spawn` is the Agent call's `tool_use_id`, `session` the calling session's id when the caller passed `--session` (omitted otherwise; tp never reads it from the environment), and `token` the claim token of the brief the spawn was made from when the caller passed `--claim-token`, and `retired` the tokens takeovers cleared (v1.29.2). Managed: `tp set` rejects it. `tp unclaim`, `tp reopen` and `tp run`'s release clear it with `started_at`, keeping only `retired`; a close keeps it, so `tp claims` can see the spawn's work as done.

**`tp claim <id> --spawn <tool_use_id> [--session <id>] [--claim-token <token>]` (v1.29.0).** One id only; `--file` selects the task file as for any write. Each value must be 1-128 of `A-Z a-z 0-9 _ -` (exit 2 otherwise, an explicit empty `--session` included, and `--session` or `--claim-token` without `--spawn` exits 2).
- An `open` task whose dependencies are done is claimed now: `started_at` is now, `duration_source` is `claimed`, `claimed_by` is set.
- A `wip` task keeps its `started_at` and `claimed_by` moves to this spawn, so a coordinator that claimed before spawning loses nothing.
- Refused with exit 4: a `done` task, a blocked one, an unknown id, and a `wip` task whose `claimed_by.spawn` is another non-empty spawn. That last refusal names `tp claim <id> --takeover` and `tp unclaim <id>`: the operator's ways out when the holding agent is gone.
- A bound file whose epic is blocked exits 1 as a plain claim does.

**`tp claim <id> --takeover` (v1.29.0).** One id, and no `--spawn`, `--session`, `--claim-token` or `--all-ready` (exit 2). On a `wip` task it clears `claimed_by.spawn` and moves `claimed_by.token` to `claimed_by.retired`, keeping the status, `started_at` and `claimed_by.session` (with no session and no retired token left, `claimed_by` goes); the next spawn from a fresh brief then binds the task as it binds a coordinator's own claim. A task that is not `wip` exits 4.

The plugin's `PreToolUse` hook on `Agent` (`hooks/pre-tool-use-agent-claim.sh`) reads the marker from `tool_input.prompt` alone: a whole line that starts with `tp-task: `, or the `"marker": "tp-task: ..."` field of a brief's JSON pasted whole; a marker inside a sentence, or in any other field, is not read. A spawn carries one task: a prompt with two different markers is refused, so no claim is left behind for a spawn that never starts. The hook runs `tp claim <id> --file <task file> --spawn <tool_use_id>` from the repository root, passing the payload's `tool_use_id` and `session_id`. A refusal, or a marker whose id or path fails its shape, exits 2 and the spawn does not happen; a prompt without a marker, and any spawn inside a `tp run` unit (`TP_UNIT_KIND` set), pass untouched. `tp brief` carries the marker as `marker` in its JSON and as the first line of its terminal text, the task file relative to the repository root; there is no marker outside git, or for an id outside `[A-Za-z0-9][A-Za-z0-9._-]*` or a task file path outside `[A-Za-z0-9._/-]`, which the hook would not read.

**A claim held in another worktree (v1.29.0).** A coordinator's claim is an uncommitted change on its own tree, so an agent's worktree, cut from `HEAD`, has the task `open`. When this tree's copy has the task `open` and another worktree's copy holds it `wip` under a spawn's claim, three commands act on that claim instead of the local copy (spec/backlog/worktree-land.md); a copy that has the task `done`, or `wip` without a spawn's claim, speaks for itself. Since v1.29.4 a linked worktree whose copy has the task `wip` under a spawn's claim (the claim was committed before the worktree was cut) routes them to the main worktree's copy when that copy has it `wip` under a spawn's claim, so a coordinator working in the main worktree may commit claims freely; a coordinator in a linked worktree leaves the claim uncommitted until `tp land`:
- `tp set <id> waiting=...` writes to the holder's copy, with a notice naming it, so the park sits beside the claim.
- `tp done <id> --commit <sha>... -- "<evidence>"` closes nothing. It refuses more than one id, a missing `--commit`, and any of `--auto-commit`, `--covered-by` and `--skip-gate` it was given (exit 2); checks the evidence and dependencies against the holder's copy, then the commits (on this worktree's `HEAD`, not on the holder's branch, every commit since the branch left it, none touching the task file, `.tp/` or the spec's review state; exit 1), then runs the gate here, on the agent's code. It then records a land request in the git common directory (`tp/land/<key>/<id>.json`, keyed by the task file's path relative to the worktree's top level) and prints `{land_requested, id, commits, claimed_in}`. A repeated `tp done` replaces the request.
- `tp commit <id>` is refused (exit 2). Each refusal's hint names the commands: `git add -A && git commit -m "<message>"` (under `hc`, a commit made with hc), then `tp done <id> --commit <sha> -- "<evidence>"`, then stop.
- In the holder's tree, `tp done` on a task a spawn claimed there refuses a `--commit` that does not exist or that its branch does not contain (exit 1), and a `--batch` row for such a task is refused the same way (a failed row); the hint names the worktree holding the commit and the agent's `tp done` there, since a worktree agent's commits reach this tree only through `tp land`.

Once `tp land` has dealt with a worktree's request, every command that writes that task in that worktree, where it is still `open` (`tp done` and its `--batch`, `tp commit`, `tp close`, `tp claim`, `tp remove`, `tp set` and its `--bulk`), exits 4 with the outcome (landed, or not landed with its cause) and writes nothing. A `tp done` there while another worktree's request for the task waits, made under the current claim, exits 4 naming that worktree, before its gate runs: the claim has moved to another agent. A request made under a claim a takeover replaced (another spawn or claim token) does not block it. The outcome is kept per task and worktree (`tp/land/<key>/outcome/`), so a request another worktree makes for the reopened task leaves it in place; the next request from the same worktree clears it.

**Claim tokens (v1.29.2).** `tp brief`, outside a `tp run` unit and outside an agent's worktree whose task another tree holds, mints a fresh claim token for every brief: a line `tp-claim-token: <token>` under the marker, `claim_token` in its JSON, and the token in the close recipe's worktree command (`tp done <id> --file <task file> --commit <sha> --claim-token <token> -- "<evidence>"`, the task file relative to the repository root, so the close resolves in a repository with several). The plugin's Agent hook passes it to `tp claim --claim-token`, which records it as `claimed_by.token`; a hook older than the token ignores the line, and the claim has none. `tp claim --takeover`, `tp unclaim`, `tp reopen` and `tp run`'s release move the token to `claimed_by.retired` (a `claimed_by` holding only `retired` is no claim), and a later `tp claim --spawn` with a retired token exits 4 naming `tp brief <id>`: a spawn from the replaced brief would share the replaced agent's token. In an agent's worktree, `tp done` against a claim that carries a token checks `--claim-token` before its gate: missing exits 2, another token exits 4 (the task was taken over), and neither message prints a token. It reads the claim again after the gate and exits 4, writing no request, when a takeover moved it while the gate ran; the worktree refusals' hints and the SubagentStop hook name `--claim-token <the token your brief names>`. The request records the claim's token. A claim without a token takes the close as before, except a `--claim-token` found in its `retired` list, which exits 4 (v1.29.3): a fresh agent claimed by an older hook carries no token. A replaced agent that closes before the fresh spawn finds no tree holding the claim, so its close writes no land request.

**`tp land` (v1.29.0).** Run in the coordinator's tree, for its task file (`--file`); run where a request's task is `open` while another tree holds it `wip` (an agent's worktree), it exits 2 before anything is touched. For each land request, in id order: a task that is no longer `wip` under the request's claim drops its request (`dropped`), still recording the worktree's outcome: landed when the task is `done` here and the branch carries every commit, otherwise not landed with why. A `done` task whose branch lacks some of the commits also lists them under `unlanded`, its hint the `git cherry-pick` that brings them in. Only the request `tp land` read is removed: one the agent wrote while the landing ran stays for the next `tp land`. Only a tree whose copy has the task `wip` under the claim the request was made under (`claimed_by.spawn`, and `claimed_by.token` when the request carries one) lands it; run in another tree while one holds that claim, `tp land` exits 2 before anything is touched. The commits are picked onto the checked-out branch (`git cherry-pick`), unless every one is already on `HEAD`; a commit whose change `HEAD` already carries under another sha (a pick a crashed run left, a hand merge) or inside a larger commit is not picked again, and the commit carrying it is recorded, and `tp done <id> --commit <landed>... -- "<evidence>"` closes the task on the landed tree, its gate included (log under `tp/land/<key>/logs/<id>.log` in the git common directory); a closed task is `landed`. A commit that no longer exists, a pick that conflicts (naming the paths) or a failed close (naming that close's own error) takes the pick back (aborting a pick still in progress, then `git reset --keep`), reopens the task as `solo` with its claim cleared, drops the request, and lists it under `reopened` with its cause, its log and the next step (`tp brief <id> --file <file>`). A conflict keeps the work: the task records as its `conflict_branch` the branch checked out in the request's worktree when it holds the conflicting commit, else the one local branch that does (none recorded when neither names one), the hint names that branch, and the next brief says to resolve the conflict rather than redo the task. A merge commit reopens the task the same way. This tree's own state refuses a request before anything is picked or after the pick is taken back: anything staged, uncommitted changes in a path the commits change, a cherry-pick, merge, revert or rebase in progress (the hint names the git command that aborts it), or any other pick git refuses without a conflict (an index lock another process still holds after the pick has retried it for 2 seconds). The request stays and is listed under `blocked`, as is a close `tp done` refused as a usage error, and a request file that cannot be read (its hint names the file to delete). The close `tp land` (and `tp run`) spawns on picked commits never hints `--skip-gate` in its log: its parent takes the pick back. Once every request is dealt with, a land that closed or reopened a task commits the task file alone, once for the whole call, when this tree is the main worktree (`commit`, the short sha): under `builtin` with tp's own commit, anything else staged staying staged and out of it, and under `hc` by handing `hc run -` a one-commit plan naming the task file alone (the one place tp runs hc); in a linked worktree tp makes no commit and names the file under `task_file_changed` for the agent to commit (spec/backlog/land-lifecycle.md). Each landed task's worktree is then removed with its branch (`git worktree remove`, `git branch -D`) when it has no uncommitted change, is not locked, its branch carries no commit beyond the request's, all of which were picked, and no task records that branch as its `conflict_branch` (`pruned: [{id, worktree, branch}]`); otherwise both stay, named under `kept: [{id, worktree, branch, reason}]` with git's lock reason where there is one. A landed task whose record held a `conflict_branch` from an earlier attempt (read before the close clears it) has that branch removed too, with the worktree that has it checked out if any, under the same checks — no other task records it, the worktree is not this tree, not locked and has no uncommitted change — once the branch still stands at the task's recorded `conflict_sha` (read with `conflict_branch` before the close; an amend, a new commit or a rebase moves it, and a record without one keeps the branch) and every commit on the branch that `HEAD` lacks is carried by its own commit among those this land picked for the task, with the same author name, author email, author date and full message, as a cherry-pick with or without a resolved conflict leaves it; one picked commit carries one old commit at most. It is listed under `pruned` (`worktree` absent when no worktree had it), or under `kept` with `branch` and a reason naming the tip it moved to, the missing record, or the first commit the land does not carry. Output: `{landed, reopened: [{id, error, log, hint}], blocked: [...], dropped, unlanded: [{id, error, hint}], commit?, task_file_changed?, commit_error?, pruned, kept}`; exit 3 when the task-file commit fails (`commit_error`), else 4 when anything is `blocked`, else 0.

**`tp claims --spawn <tool_use_id>` (v1.29.0).** Read-only, one line of JSON: `{spawn, tasks: [{id, file, accounted}], unaccounted: [ids]}`. It reads every `*.tasks.json` git sees in every worktree listed by `git worktree list --porcelain`, matching copies by their path relative to each worktree root. Only a copy whose `claimed_by.spawn` is the id speaks for the claim: the task is listed when one does, and accounted for when one has it `done`, or `wip` with `waiting` set, or when a land request waits for it. A copy cut before the claim says nothing of it, so a hold it kept, or a close made before the claim, does not count. The plugin's `SubagentStop` hook (`hooks/subagent-stop-claim.sh`) reads the agent's spawn id from `toolUseId` in the `.meta.json` beside `agent_transcript_path`, and while `unaccounted` is not empty blocks the stop once with `{"decision":"block","reason":...}` naming, for each task, `tp done <id> --file <file> -- "<evidence>"` (with `--commit <sha>` under `hc`, or in a git worktree of the agent's own after committing there) and `tp set <id> waiting="<what>" --file <file>`, to run from the repository root. It passes when `stop_hook_active` is true, when there is no meta.json or no claim, inside a `tp run` unit, and when the `tp` on PATH predates `tp claims`.

**`tp pool --session <id> [--live <spawn>]... [--unresolved <n>]` (v1.29.0).** Read-only JSON for a coordinator session, one that claimed through Agent spawns (`claimed_by.session`), in the current tree. A session that never claimed in this repository is no coordinator: `cap` 0 and nothing to ask. Otherwise:
- Each `wip` task the session claimed falls in one class, the first that holds: `landing` (a land request waits for it), `running` (its spawn is in `--live`), `unmerged` (another worktree's copy carrying the same spawn has it `done`), `parked` (`waiting` set here, or `wip` with `waiting` in another worktree's copy carrying the same spawn), `respawn` (claimed by the session with no spawn, as `--takeover` leaves it) or `orphans`. A `done` task whose spawn is in `--live` is also `running`: its agent is still finishing. `running` and `parked` hold a slot, and so does a `landing` claim whose spawn is in `--live` (its agent has not stopped yet); the rest hold none. A task a failed landing reopened under the session's claim keeps the session its file's coordinator while the task is `open`, so the task is offered under `ready` again.
- `unresolved` counts live agents whose spawn is unknown: each holds a slot, and while any is counted no claim is an orphan, since it may be that agent's.
- `cap` is the smallest effective `run_max_parallel` of the task files the session claimed in; `free` is `cap` minus `running`, `parked` and `unresolved`, at least 0.
- `ready` lists what `tp run`'s implement pick would start beside the file's `wip` tasks: ready tasks in its order whose `touches` overlap no `wip` task's, a solo task only while nothing is `wip`. It leaves out a held task, a task another worktree's copy has `done`, and every task of a file whose epic is blocked.
- `ask` is true when `landing` is not empty, slot or no slot, or when a slot is free and `ready`, `orphans` or `respawn` is not empty. `reason` then opens with the `tp land --file <file>` call for each file with a `landing` task (as `(cd <project> && tp land --file <file>)` when the file's project lies below the repository root), and names up to `free` ready tasks with `tp brief <id> --file <file>`, each `respawn` and `orphans` claim with its way back, and `tp set <id> waiting="<why>" --file <task file>` as the way to hold a task back, all to run from the repository root.

`tp pool --stop-hook` reads Claude Code's `Stop` input on stdin instead (`session_id`, `cwd`, `transcript_path`, `stop_hook_active`, `background_tasks`). It maps each running `subagent` entry to its spawn through `toolUseId` in `<transcript_path without .jsonl>/subagents/agent-<id>.meta.json`, counting one it cannot read as unresolved, and prints `{"decision":"block","reason":...}` when `ask` holds, otherwise nothing; it always exits 0, and prints nothing when `stop_hook_active` is true or the payload has no `background_tasks` (it then says nothing of which agents live, so no claim may be called lost). With no ready task, `tp next` lists open tasks a dependency blocks under `blocked`, held ones under `held`, and ready ones it passes over because their `touches` overlap a held task's under `overlapping` (`{id, held_by}`). The plugin's second `Stop` hook (`hooks/stop-fill-pool.sh`) passes that decision on, and stands aside inside a `tp run` unit and when `tp` is not on PATH or has no `pool`.
**`duration_source` (v0.30.0).** `claimed` when `started_at` came from an explicit claim (`tp claim`, `tp next`, `tp next --brief`); `implicit` when it came from an implicit claim (a bare `tp done`, or `tp commit` on an open task). Managed (`tp set` rejects; `tp reopen` clears). `tp report` carries it per task and excludes `implicit`-duration tasks from `estimation_accuracy` under a separate `implicit_duration` count; a `--covered-by` close is excluded from accuracy under `excluded_from_accuracy` (no measured span).

**Close checkpoint (v0.29.0, §5.1).** Under `builtin`, `tp done --auto-commit` folds the closure into the implementation commit: tp stages the implementation files with the task file still `wip`, commits (sha `C1`), writes the closure record (`status: done`, `closed_at`, `gate_passed_at`, `commit_sha`/`commit_shas` = `C1`), then `git commit --amend --no-edit` folds it in (sha `C2`). The amend runs only when `HEAD` is still `C1` and the working-tree diff lists only paths tp itself wrote this command; otherwise tp makes a separate follow-up `chore(tp): record <id> closure` commit leaving `C1` as `commit_sha`. Either path leaves `git status` clean for tp-owned paths. `commit_sha`/`commit_shas[0]` records the pre-amend `C1` (never the post-amend `C2`), so `suggested_files` (§11) reads `C1`'s diff. `tp commit` takes the same commit-and-amend path but closes nothing: what it folds in is the task still `wip` with `commit_sha`/`commit_shas` = `C1` and `commit_files`, no gate runs, and a later `tp done` closes it. Under `hc`, tp classifies instead of committing — see the `bookkeeping` field of `tp resume` for the tp-owned files a close legitimately leaves modified.

### `tp keep` — the keep-list

`.tp/local.json` (git-ignored, repo-scoped) gains `keep_uncommitted: [{path, reason}]`.

| Command | Purpose |
|---------|---------|
| `tp keep <path> "<reason>"` | add or update (a repeated path overwrites; path stored repo-root-relative from any subdirectory; a missing reason or malformed glob exits 2) |
| `tp keep --remove <path>` | drop an entry (an absent path is a no-op, exit 0) |
| `tp keep --list` | print the keep-list as JSON (`[]` when empty) |

Matching is Go `filepath.Match` (`*`/`?` do not cross `/`, no `**`); the first matching entry supplies the reason. After a successful close, `tp done`/`tp close` print a one-line stderr warning naming any uncommitted change not on the keep-list (exit 0; tp never commits or discards it).

## Unattended Run (v0.35.0)

`tp run [spec]` drives the whole cycle: read the cycle state through the same path `tp resume` uses,
stop if it is releasable, take `next_units`, spawn one runner process per unit, re-read the state
**from disk**, check caps, loop. A unit's result is whatever it wrote to disk; the driver reads a
child's exit code and one spend number and nothing else it said. `tp resume` stays the single
authority on whether the cycle is finished — `tp run` holds no opinion of its own.

It resolves the task file exactly as `tp resume` does (spec positional, `--file`, or discovery) and
takes a **run-scoped** lock at `.tp/locks/run-<key>.lock` (`<key>`: see Run state below), distinct from the task-file write lock
and held for the whole run, so a second `tp run` over the same task file exits 4. It never holds the
task-file write lock while a child is in flight — that lock stays the children's, taken and released
by each `tp` write they make.

| Mode | Exits | Lock | Writes run state |
|------|-------|------|------------------|
| `tp run` | **0** on `stop_reason: converged`, **4** on every other stop reason, **2** on a usage error raised before the loop starts, **3** before the loop when the cycle's task file belongs to another project or that project's `.tp/config.json` cannot be read (v1.12.0; so is `--dry-run`) | run lock | yes |
| `tp run --status` | **0** whenever it can report, **3** when no run state exists for the resolved task file | none | no |
| `tp run --dry-run` | **0** | none | no |

`tp run` prints `{run_id, phase, stop_reason, units}`, plus `notify: {cmd, exit_code, error}` when a
`notify_cmd` ran, and `worktree_setup: {id, log_path}` when it stopped on `worktree-setup-failed`.
`--dry-run` prints `{phase, round, next_units}` — the units the loop would spawn next — so it is
safe to point at a cycle another run is already driving; beside a live pool its `next_units` is
empty and it adds `running_units`, as `tp resume` does (Implement pool, below).

### Unit kinds

A unit is the smallest piece of work that ends in a durable write. `next_units` returns these eleven
kinds and no others; `(kind, id)` identifies a unit, and `id` is its durable subject.

| Kind | `id` | Durable write | Concurrency | `brief_command` |
|------|------|---------------|-------------|-----------------|
| `implement` | task id | the task's `status` is `done`; in a pool, a pending close for the task | alone, or side by side in an implement pool (v1.19.0) | `tp next --brief`; `tp brief <id>` in a pool |
| `review-role` | role id | `$TP_ROUND_DIR/role-$TP_UNIT_ID.ndjson` exists and every content line parses | parallel with sibling roles | `tp review <spec> --role <role>` |
| `review-record` | round number | `$TP_ROUND_DIR/merged.ndjson` **and** a review round file for `$TP_ROUND` exist | alone | `[ -f "$TP_ROUND_DIR/merged.ndjson" ] \|\| tp review --merge "$TP_ROUND_DIR"/role-*.ndjson -o "$TP_ROUND_DIR/merged.ndjson" && tp review <spec> --record "$TP_ROUND_DIR/merged.ndjson"` |
| `review-resolve` | spec base name | every finding in `$TP_ROUND_DIR/merged.ndjson` carries a disposition | alone | `tp review <spec> --status` |
| `decompose` | spec base name | the task file holds at least one task | alone | `tp resume` |
| `audit-role` | role id | `$TP_ROUND_DIR/role-$TP_UNIT_ID.ndjson` exists and every content line parses | parallel with sibling roles | `tp audit <spec> --role <role>` |
| `audit-record` | round number | `$TP_ROUND_DIR/merged.ndjson` **and** an audit round file for `$TP_ROUND` exist | alone | the `tp audit` form of the review-record command above |
| `audit-fix` | the finding's `role:item_id` | every non-`PASS` row under that key carries a disposition in the round's results file; when a task audit holds the key's latest grading, in that task audit's round file, with nothing under the key left undisposed in the results file | alone | `tp audit <spec> --status`; for a task-audit row, `tp audit <spec> --status && echo 'fix <key>, graded in <file>, then claim it: tp audit <file> --resolve <key> fixed "<evidence>"'` |
| `task-audit-role` (v1.22.0) | role id | `$TP_ROUND_DIR/role-$TP_UNIT_ID.ndjson` exists and every content line parses, in the task audit's own round directory (`task-audit-r<seq>`) | parallel with sibling roles | `tp audit <spec> --task-audit --role <id>` |
| `task-audit-record` (v1.22.0) | the task audit's seq | the state directory holds `task-audit-<seq>.ndjson` | alone | `tp audit <spec> --task-audit --record-inbox` |
| `decision` (v1.31.0) | up to 5 undecided request ids, comma-joined (`F3,F4`) | none of its requests is still undecided | alone; offered when an undecided request exists and no implement unit is ready or running (in the implement phase, and first in the audit phase) | `tp found decide <ids>` |

An attempt **succeeded** when the child exited 0 **and** the kind's durable write is present; either
alone is a failed attempt. Every predicate is a state, never a delta, which is what lets the `Stop`
hook and the driver test the same condition. The merge step of a record brief is guarded by the
merged file's absence, so a retried record unit never merges over the dispositions `review-resolve`
and `audit-fix` accumulate in that file. In both phases the record step is chained onto it with
`&&`, so a merge that refuses ends the unit at its own stderr diagnosis instead of walking into
`--record`. The `[ -f X ] || merge -o X && record X` form reaches `record` on both live paths,
because a shell reads it as `(A || B) && C`: the guarded path (`X` present, merge skipped) and the
merged path (`X` absent, merge exits 0) each run the record, and only a refused merge stops the
chain. That is a real fence — neither merge leaves anything at `-o` when it refuses.

**The emitted brief differs from the form above in its quoting.** `recordBriefCommand` in
`internal/engine/briefcommand.go` leaves `$TP_ROUND_DIR` bare, so an unset variable merges into
`/merged.ndjson` and a value with a space splits into two arguments. The form above quotes the
variable and leaves the glob outside the quotes (`"$TP_ROUND_DIR"/role-*.ndjson`); run that form.

A role unit writes `role-<id>.ndjson.part`; the **driver's rename** to the final name on exit 0 is
what completes the durable write, so a crashed unit's partial file is never mistaken for a clean
role. A role file's predicate reads content lines only — blank and whitespace-only lines are
ignored, so a trailing newline never fails a role.

Under a run every prompt a round emits has a role unit: one per active corpus role and, on a review
round that carries the built-in `regression` prompt (from round 2, when a section changed since the
newest earlier snapshot or a recorded finding is resolved `fixed`), one more `review-role` unit whose
id is `regression`, after the corpus roles. The oracle and the emission read the same predicate, so
neither side can name a role the other lacks. The regression unit counts against `run_max_units`
like any other unit.

### Implement pool (v1.19.0; rolling slots since v1.25.0)

With `run_max_parallel` above 1 the implement phase runs a **pool** of that many slots. The oracle
fills the free slots with the task `tp next` would take, then each later ready task whose `touches`
overlap none of the running tasks' or those already taken. Two globs overlap unless their literal
prefixes diverge, compared case-insensitively, and an empty literal prefix overlaps everything.
`touches` are a hint (v1.20.0): only touches both tasks name can be compared, so a task without
them joins the pool unscreened, and a clash is caught by the pick and the gate: whichever unit of
the pair integrates second is discarded and rerun alone. A wip task that no pool runs (an
interrupted unit) is resumed alone. A task `wip` under an agent spawn's claim (`claimed_by.spawn`) is that
agent's (v1.29.4): `tp next`, `tp brief` with no id, `tp resume`'s implement preview and `next_action`, and
`tp run`'s `next_units` never offer it to resume; `tp pool` counts it against `run_max_parallel`, while
`tp run`, whose own units never carry a spawn claim, passes over it; when agents hold every task that could run, `tp next` and `tp brief` exit 4 with `agent_held` and
a hint, and `tp resume` reports no blocker, its `next_action.command` `tp pool --session <session>`
(`tp land` when the claim has no session). A task carrying `solo: true` (managed: set by a failed
integration, never by hand), or one whose id is unsafe in a branch name or a path (anything but
letters, digits, `.`, `_` and `-`, a `..`, a trailing `.` or a `.lock` suffix), or one whose `touches`
overlap `.tp/config.json` (a unit's commit may not change `.tp/`, so only the main tree can commit
it; a broad glob such as `*` counts), never joins the pool
and, when it is next, runs alone. Either one, next in line while the pool runs, starts nothing: the
pool drains for it, and it runs alone in the main tree once the pool is empty. A pool starts with two
or more units; one unit with an empty pool is the ordinary implement unit. `tp run` integrates its
own pool's pending closes; a hand coordinator's worktree agents are integrated by `tp land`, with
`tp pool` naming its slots (both above).

The slots roll (v1.25.0): each unit is integrated on the main branch as soon as it exits, and its
slot is refilled from the oracle, with the running units named, while the others still run. One
goroutine does every main-branch step, so nothing starts while a unit is integrated and the main
branch's gates run one at a time. A task-audit batch that falls due drains the pool the same way.

`touches` is a JSON array of globs relative to the project root, read as Go's `path.Match` (`*`
stays inside one directory). `dir/` or `dir/**` takes a whole subtree; `**` anywhere else is refused
by `tp validate` and `tp set`.

- **Claim and worktrees.** As each unit starts, the driver claims its task, then adds a git worktree
  under the system temporary directory (`tp-worktrees/<project hash>/<cycle tag>/<run id>/<task
  id>`) on a branch `tp-unit/<cycle tag>/<run id>/<task id>` from the main branch's `HEAD`; the
  cycle tag keys both to the task file, so a run over another task file never touches them. The
  child is spawned in its worktree with `TP_FILE` naming the main tree's task file by absolute path,
  its brief is `tp brief <id>` (naming the worktree's absolute root, under which its file tools take
  absolute paths), and its run-state row carries `worktree`. A failed attempt is retried
  in the same worktree while its budget lasts.
- **Worktree setup (v1.24.0).** When `.tp/config.json`'s `workflow` block sets `worktree_setup_cmd`,
  read there alone as each pool starts, the driver runs it in each new worktree before that unit is
  spawned. A value there that is not a string stops the run with `driver-error` before anything is
  claimed. Its working directory is the worktree's copy of
  the project directory, the one `TP_MAIN_ROOT` names in the main tree (the same as the worktree
  root unless the project lives below the git top level); its environment is the driver's plus
  `TP_MAIN_ROOT` (absolute), `TP_UNIT_ID` and `TP_UNATTENDED=1`; stdin is closed; stdout and stderr
  go to `$TP_RUN_DIR/setup-<id>.log`; its timeout is `gate_timeout_seconds`, and on unix a timeout
  kills its whole process group, anything it backgrounded included. Afterwards the worktree's
  `HEAD` must name the same commit and branch, and `git status --porcelain` there must print
  nothing, untracked files and submodules included, so the command may write ignored files only: a
  copy-on-write clone of a build cache, a link, a dependency fetch. A non-zero exit, a timeout, a
  moved `HEAD` or a dirty tree releases that one unit before it runs (its task back to open, its
  worktree and `tp-unit/` branch removed, no attempt spent, `solo` untouched); the units already
  running drain and are integrated, and the run stops with `worktree-setup-failed`, with no retry.
  A failed `git worktree add` releases its unit the same way and stops with `driver-error`, and so
  does a release that leaves a worktree on disk or cannot release the task. When a setup failed and
  its release failed too, the stop is
  `driver-error`: `tp run` prints no payload, the setup's notice on stderr names its log, and the
  run state keeps its `setups` row. `SIGINT`/`SIGTERM` during a setup kills it, releases its unit
  and stops the run with `interrupted`. Each setup's wall time is written to its log and to the
  run state's `setups`; it is not a unit attempt, so `run_max_units` and the budget do not count
  it, but it is part of the run's elapsed time, so `run_max_wall_clock_seconds` and
  `totals.wall_clock_seconds` do. A unit's gate in its worktree may pass on ignored files the setup
  supplied, and when the close reuses that result on the main branch (v1.21.0, below) the main
  tree's own ignored files are never gated. A resumed wip task, a `solo` task and a unit started
  with an empty pool run in the main tree and get no setup; crash recovery makes no worktrees.
  Setting or changing the
  command is the operator's (`tp set --workflow --project worktree_setup_cmd=<command>`); the
  task-level setter refuses it (exit 2), a task file's `workflow.worktree_setup_cmd` is a
  `tp validate` error that `tp import` refuses too ("read only from the project layer; move it to
  .tp/config.json"), under `TP_UNATTENDED` both setters refuse it (exit 2, escalated as `other`),
  and a unit's commit that changes it is refused like any change to `.tp/`.
- **The unit asks; the driver closes.** In a linked worktree of the task file's repository,
  `tp brief <id>` gives the worktree close: the task's `touches`, commit on the branch (with hc
  under `commit_strategy: hc`), run only the tests the change needs while the units beside it run
  theirs, and ask for the close, which runs the gate in the worktree. `tp done <id> --commit <sha>... -- "<evidence>"` there checks the
  evidence and the commits, runs the quality gate in the worktree (from the project's directory in
  it) and closes nothing: on a red gate it exits 4 like any close, leaves `last_failure` under the
  main tree's root and writes no request (v1.20.0); on a green one it writes a pending close to
  `.tp/runs/pending/<key>/<id>.json`. `--commit` is required, must name every commit the branch made
  since it left the main branch (recorded in branch order), and the close names one task;
  `--auto-commit`, `--covered-by` and `--skip-gate` are usage errors (exit 2). A sha that is not on
  the unit's branch, is already on the main branch, or changes the task file, the spec's
  `.tp-review/` or the project's `.tp/`, or a set short of the branch's commits, is refused (exit 1)
  and nothing is written. A task whose `touches` overlap `.tp/config.json` gets no worktree close:
  its brief says to work and close in the main tree, naming its root, and keeps the claim token.
- **Integration.** As each unit exits, whatever it ended as, the driver integrates its pending
  close: it records the `HEAD` it picks onto, cherry-picks the commits onto the main branch and
  runs `tp done <id> --commit <picked sha>... -- "<evidence>"` there, so the gate and the record are
  `tp done`'s. The pick, its abort and the reset wait out an index lock another process holds (up
  to 2 seconds). A conflicting pick or a failing gate aborts a pick still in progress, resets the
  main branch to before the pick with `git reset --keep` (the task file's other closes survive),
  writes `last_failure`, reopens the task and sets `solo: true`, so it runs alone next. A conflict is
  reported as `commit <sha> conflicts with the main branch in <paths>`, and it is resolved, not
  redone: the unit's branch is kept and the task records it as `conflict_branch` (managed, above;
  set only on a conflict, kept by a later reopen, cleared by every close), so it survives a driver restart, and the next brief for
  the task carries `task.conflict_branch` and an "Earlier work" section telling the unit to bring
  that branch onto its own (`git cherry-pick HEAD..<branch>`; a merge commit is refused by `tp land`'s pick), resolve the
  conflicts, re-run its tests and close as usual. A close that fails
  after the operator's signal is not the unit's failure: the pick is taken back and the pending
  close kept for the next run. A usage refusal from that `tp done` stops the run as a driver error,
  and the pool then drains without picking anything more onto the main branch; the requests left
  wait for the next run. A picked diff that leaves the task's `touches` is reported on stderr and
  not reopened. The unit's worktree is then removed, and its branch once its task is done.
- **Stopping.** An escalation, a unit that spent its attempts, the operator's signal, a reached cap
  or an error drains the pool: nothing more is spawned, retries included, every running child is
  waited for and integrated, and then the run records its stop. After an integration's driver
  error the children are waited for but nothing more is picked; their requests wait for the next
  run. A driver error outranks a setup failure seen before it, and the result names both.
- **A crash** leaves pending closes, worktrees or `tp-unit/` branches, and run-state rows with no
  exit code. `tp resume` names the pending
  closes under `pending_closes`, and its `next_action` is `tp run`, which integrates them before its
  first pool. It reads what an interrupted pick left by patch id: the unit's whole pick is closed
  rather than picked again, a prefix of it (a crash between two picks) is taken back and picked
  again, and a main branch that no longer contains the pick's start, or holds any other history since
  it, is a driver error for the operator to judge, left as it is; a close for a task already done is
  dropped. It then removes its own cycle's worktrees. A task whose unit never asked to close (it
  escalated, ran out of attempts or was cut off by the crash) stays wip and is resumed alone, and
  its unit's branch, with whatever it committed, is kept: the driver says so on stderr, `tp resume`
  names it under `unit_branches` while its task is not done, and the first `tp run` after the task
  is done deletes it (v1.19.1). A crashed run's open rows are abandoned: the next run's state
  replaces them. A unit the crashed run left live is not: the next run waits for it before it
  integrates or removes anything, and says on stderr which units and pids it waits for. A unit is
  live only when all three hold: the dead run's state lists it in `pool` (it was never
  integrated), the pid of its own child, recorded on its row (`pid`) at spawn, is alive, and its
  unit lock (`.tp/locks/run-<key>-unit-<id>.lock`, handed to its child) is held. A daemon the unit
  left behind keeps the lock but not the pid, and a clean stop leaves an empty `pool`, so neither is
  waited for. On Windows no lock is taken.
- **Reading a live run (v1.25.0).** While a run holds the run lock and its state has no
  `stop_reason`, its `pool` names the running units: a unit is a member from its claim through its
  setup and its exit until it is integrated. With the run lock free, the units the dead run left
  live, by the three-part rule above, are read as running too, so the reader and a restarted run
  agree; a run that waits for them carries them, with their pids, into its own `pool`. One rule
  holds for every outside reader: **while a pool is live, nothing offers a unit.** `tp resume`
  names them under `running_units`, its `next_units` is empty, and its `next_action` says a live
  run starts the next units itself and a new one waits for these first, and carries no command;
  this outranks a pending close. `tp run --dry-run` prints the same `running_units` and an empty
  `next_units` (it has no `next_action`), and says on stderr that a run is in progress. `tp export`
  and the dashboard read the cycle the same way. With an empty pool (a run at `run_max_parallel` 1,
  or no live run) all of them print what they always did. A run that starts
  while one of them probes the lock waits up to a second for it rather than reporting the lock busy.
- **Limits.** A worktree is a fresh checkout of `HEAD`, without ignored files (dependencies, `.env`,
  build output), and the unit's gate runs there; `tp run --dry-run` says so on stderr before a pool.
  A project whose units or gate need them sets `worktree_setup_cmd` to prepare each worktree (above)
  or keeps `run_max_parallel` at 1; a hand coordinator's worktrees get no setup from tp: the coordinator
  prepares each one itself, or uses `tp run`. `tp validate` names every open task without `touches` in one warning while
  `run_max_parallel` is above 1, and the warning names `worktree_setup_cmd`. The caps are read
  before every spawn in a pool, retries included, so `run_max_units` is never passed; the spend and
  wall-clock caps can be, by the units still running while the pool drains.
- **Test load.** Each unit runs the quality gate in its own worktree when it asks for the close, so
  up to `run_max_parallel` gates can run at once; the driver's integration gates on the main branch
  run one at a time, and a slot freed by an integration is refilled only after its gate ends, so a
  main gate and the unit gates beside it are at most `run_max_parallel` together.
  `run_max_parallel_gates` (v1.26.0) bounds them further, below. Between those, the worktree brief
  asks each unit to run targeted package tests directly and a full suite only through `tp gate`,
  and nothing enforces it.
- **Gate slots (v1.26.0).** With `run_max_parallel_gates` at N above 0, at most N quality gates run
  at once in a run, the main-branch gate included: a unit's worktree gate inside its `tp done`,
  `tp gate` inside the run, and the main-branch close the driver spawns. Each takes one of N
  `flock`ed files under `$TP_RUN_DIR/gate-slots/` before its command starts and frees it as soon as
  the gate is done; the kernel frees the slot of a holder that dies. The gate's command leads a
  process group of its own, which only the timeout and a signal tp catches kill. A gate that exits
  on its own, pass or fail, has nothing killed: what it left running (a build server shared across
  gates) runs on outside the cap, as before gate slots, and a leftover that still holds the output
  pipe is waited for at most a second, so it never holds the slot. Off Unix there is no group, and
  that one-second bound is all that applies. The command runs without the
  run's slot variables (`TP_RUN_DIR`, `TP_UNIT_SEQ`, `TP_GATE_MAIN_SLOTS`, `TP_GATE_MAIN_TIMES`), so
  a `tp` call inside a gate is a call by hand and takes no slot of the same run. A reused gate
  (below) takes no slot, and a `tp done` or `tp gate` run by hand outside a run takes none. The main
  gate goes first: while it waits it holds `gate-slots/main.lock` exclusively, and a unit gate tries
  the slots only under a shared hold of it, so the first slot to free is the main gate's. Between
  unit gates, slots are **polled, not queued fairly**: a gate that has waited longest is not served
  first, and the run state records each wait so the longest is visible. `gate_timeout_seconds`
  starts once a slot is taken, so a wait neither times out the gate nor kills the unit nor spends an
  attempt; the run's elapsed time, which `run_max_wall_clock_seconds` measures, includes it.
  SIGINT, SIGTERM, SIGHUP or SIGQUIT while waiting exits the child at 4 without a gate and without
  asking for the close; during the gate it kills the gate's process group first, then exits 4 the
  same way. Since the gate has its own group, a signal sent to tp's group reaches the gate only
  through tp. SIGKILL to tp, or to its group from above, cannot be caught: it orphans the gate,
  whose processes run on outside the cap until they end, and a wait it cut short is counted up to
  when the driver reads the unit's gate times. 0 (the default) means no cap. Limits:
  - The cap is **per run, not per machine**: two runs at once, two cycles in two checkouts
    included, each get the full N.
  - Lowering `run_max_parallel_gates` mid-run applies to gates that take a slot after the change;
    a holder of a slot numbered above the new cap finishes its gate beside the new takers.
  - A background `tp gate` that outlives its unit still holds its slot until it is done, but its
    times arrive after the driver read the unit's row, so they are lost.
- **`tp gate` (v1.26.0).** Runs the resolved `quality_gate` on the current checkout and closes
  nothing. It runs where `tp done` runs the gate: in a unit's worktree, the worktree; elsewhere,
  the repository root above the task file. Outside a unit's worktree a task file of another project
  is refused at exit 3, as for `tp done`. Inside a run it takes a gate slot as above; outside one it
  runs at once. On a pass it prints `{passed, gate_cmd, dir, recorded}`. Inside a run it writes
  `$TP_RUN_DIR/gate-pass-<seq>.json` (the tree and the gate command, `recorded: true`) when the
  pass stands for a committed tree: in a unit's worktree a clean checkout's `HEAD` tree; on the main
  tree `HEAD`'s tree while only tp's own paths differ from it (the claimed task file, the spec's
  `.tp-review/`, `.tp/`). The
  tree is read before the gate and again after it, and a gate that changed it records nothing. The
  unit's following `tp done` on that same tree with the same gate command does not run the gate
  again (stderr: `gate reused from tp gate`), in a worktree or on the main tree; in a worktree it
  still records `gated_tree` for the main-branch reuse below. Exit 0 on a pass; 4 when the gate
  fails or times out (the same error object as `tp done`'s gate failure: `gate_cmd`, `exit_code`,
  `output_tail`, and for a command sh could not run the same fix-the-command hint) or when a signal
  ends the slot wait or the gate; 3 when no task file is found or it is another project's. A
  project with no `quality_gate` is legal: there `tp gate` runs nothing and exits 0 with
  `{passed: true, gate_configured: false, message: "no quality_gate configured; nothing to gate"}`,
  in a run or not.
- **A gate on the same tree runs once (v1.21.0).** When the unit's worktree was clean as its gate
  ran, the pending close records the tree it gated (`gated_tree`) and the gate command. The close on
  the main branch then reuses that result instead of running the gate again when the main branch's
  `HEAD` holds that same tree, its working tree differs from `HEAD` only in paths tp writes, and the
  resolved gate command is the same. It says so on stderr (the integrate log keeps it), and the task's
  `gate_passed_at` is the unit's gate time. Anything unequal, a `tp keep` file on the main branch
  included, runs the gate. Paths under `.tp/` count as tp's own, so an uncommitted change to the gate's
  timeout, the checks or the role corpus there does not stop the reuse; one to `quality_gate` does, since
  the command is compared. This is not `--skip-gate`: a gate ran on that exact tree. The first unit a
  group integrates onto an unmoved main branch is the usual case.
### Stop reasons

A run stops for exactly one reason, recorded verbatim in the run state. Caps bound a run; they never
conclude it — **every non-converged stop is a report to a human, never an acceptance**, and no stop
reason ever records a round, marks a phase converged, or closes a task its own unit did not close.

| `stop_reason` | Cause |
|---|---|
| `converged` | the oracle reports `phase: release` — the only exit-0 stop |
| `cap-units` | spawned children reached `run_max_units` (a retry counts again) |
| `cap-wall-clock` | elapsed seconds reached `run_max_wall_clock_seconds` |
| `cap-budget` | accrued spend reached `run_max_budget_usd`; disabled when that value is 0 |
| `escalation` | a unit wrote an escalation record |
| `unit-failure` | one unit exhausted its `1 + run_max_unit_retries` attempts |
| `no-units` | the oracle reports no pending units and the cycle is not releasable |
| `interrupted` | `SIGINT`/`SIGTERM`: in-flight children finish, no new unit is spawned, run state is written |
| `driver-error` | the driver could not spawn a unit or write its own state, or an implement pool's `git worktree add` failed — charged to the driver, not to the unit |
| `worktree-setup-failed` | an implement unit's `worktree_setup_cmd` exited non-zero, timed out, moved `HEAD` or left its worktree dirty; that unit was released before it ran and the pool drained (v1.24.0; one unit since v1.25.0) |

When one checkpoint satisfies several rows the recorded reason is the first of `converged`,
`driver-error`, `worktree-setup-failed`, `escalation`, `unit-failure`, `interrupted`, `cap-budget`, `cap-wall-clock`,
`cap-units`, `no-units`. Caps are evaluated **between iterations only**: children already spawned run
to completion, so a run can overshoot its wall-clock and budget caps by at most one iteration, and
the driver kills nothing.

### Run state, logs and `--status`

Run state lives at `.tp/run-<key>.json` (git-ignored, named per task file because the run lock is
per task file). `<key>` is the task file's base, path-escaped (unchanged for an ordinary name), for
a task file at the project root, and for one below it its directory and base escaped into one name
(`x/a.tasks.json` → `x%2Fa`, v1.12.0), so two same-base task files in different directories, or a
root file named `x%2Fa.tasks.json`, never share run state. The run lock
(`.tp/locks/run-<key>.lock`) and the last-failure record (`.tp/last_failure-<key>.json`) use the
same key, all three computed against the task file's project root and kept in its `.tp/`, so a run
started from a subdirectory is the one `tp run --status` reports from the root. A nested task
file's round collected under the pre-1.12.0 `.tp/rounds/<base>/<phase>-r<N>` is not read after the
upgrade: the driver spawns that round's role units again, and once the respawned round is recorded
the old directory can be deleted by hand. `scripts/clean-emissions.sh` reports it as an
`old-layout round dir` (with the tp plugin installed, run
`${CLAUDE_PLUGIN_ROOT}/scripts/clean-emissions.sh` from the project root). The run state:

```json
{"run_id": "", "started_at": "", "phase": "", "stop_reason": null,
 "totals": {"units": 0, "wall_clock_seconds": 0, "spend_usd": 0,
            "main_gate_wait_seconds": 0, "main_gate_wait_max_seconds": 0},
 "units": [{"seq": 0, "kind": "", "id": "", "attempt": 1, "exit_code": 0,
            "duration_seconds": 0, "spend_usd": null, "log_path": "", "worktree": "", "pid": 0,
            "gate_seconds": 0, "wait_seconds": 0}],
 "setups": [{"id": "", "exit_code": 0, "duration_seconds": 0, "log_path": ""}],
 "main_gates": [{"id": "", "wait_seconds": 0, "gate_seconds": 0}],
 "pool": [""], "orphans": {"": 0}}
```

`gate_seconds` and `wait_seconds` (v1.26.0) are a unit attempt's quality-gate time and its wait for
a gate slot, summed over every slot-taking gate the attempt ran (its `tp gate` calls and its
close's gate). They are recorded only while `run_max_parallel_gates` is above 0, since only a
gate that takes a slot is timed, and are absent on an attempt that took no slot.
`duration_seconds` stays the whole attempt, both included. `main_gates` holds one row per
main-branch close whose gate took a slot, with its wait and gate time (a reused gate takes none
and has no row); `totals.main_gate_wait_seconds` sums those waits and
`totals.main_gate_wait_max_seconds` keeps the longest, both absent while they are 0. The longest
unit wait is the largest `wait_seconds` over the rows.

`worktree` (v1.25.0) is the unit's worktree, absent for a unit in the main tree, and `pid` the
pid of a pooled unit's own child once it has started. `pool` (v1.25.0) lists the ids of the rolling
pool's units, absent when the pool is empty. `orphans` maps the units a dead run left live, which
this run carried into its `pool` while it waits for them, to their pids; absent when there are
none.

`setups` (v1.24.0) holds one row per `worktree_setup_cmd` run, `exit_code` null on a timeout or a
signal, and is absent when no setup ran. A setup is not a unit attempt: it has no `seq`, and
`totals.units` and `totals.spend_usd` do not count it. Its time is inside the run's elapsed time,
which `totals.wall_clock_seconds` and `run_max_wall_clock_seconds` measure.

A row is appended before its child is spawned (`exit_code`, `duration_seconds`, `spend_usd` null) and
updated in place when the child exits; both writes are atomic (temp + rename) because concurrent
siblings write rows in the same iteration. **The file is observability, not truth** — no decision
of the driver's reads it back, and a new run restarts the accrued totals at zero. Outside readers
(`tp resume`, `tp run --dry-run`, `tp export`, the dashboard) read its `pool` while the run lock is
held, and only to say a pool is running, never to decide anything. `seq`
counts unit *attempts*, so `totals.units` and `--status`'s `units_done` read the same number.

Each unit's log is `$TP_RUN_DIR/<seq>-<kind>-<id>.jsonl`. A runner template that omits `{log_path}`
has its stdout and stderr redirected there by the driver; one that uses the placeholder receives that
same path and owns the file. Both built-in templates take the first form. The driver reads only the
spend key from the final line and never reads a log into any context.

`tp run --status` reports `{phase, run_id, started_at, units_done, wall_clock_seconds, spend_usd,
caps: {max_units, max_wall_clock_seconds, max_budget_usd}, running: [{seq, kind, id, attempt,
worktree?, started_at}], last_unit: {…the whole row…}, last_finished: {kind, id, attempt, exit_code,
duration_seconds}, stop_reason, run_state}`. `last_unit` is the latest attempt to start, often still
running; `last_finished` is the exited attempt that ended last by `started_at` plus `duration_seconds`,
by sequence within a second, and null while none has exited. `running` lists the
attempts whose `exit_code` is still null, each with the RFC 3339 UTC time its row was appended, and
only while `run_state` is `in_flight`: a stopped or crashed run holds nothing, so it is `[]`.
`run_state` is `stopped` once `stop_reason` is set, otherwise `in_flight`
when `.tp/locks/run-<key>.lock` is held and `crashed` when it is not — the lock is the only evidence
separating the last two. On a stop in the audit phase it also carries `spec_coverage_clean_rounds`,
`role_streaks` and `divergence`, verbatim from `tp audit --status`; when the auditor role corpus
cannot be read those three are left out and `audit_signals_omitted` names the read error. Under `--compact` `stop_reason`,
the cap totals, `running` and `last_finished` survive and `last_unit` — its log path with it — is stripped.

### The child environment

Every child is spawned in the repository root with stdin closed and these variables, applied **after**
the `runner.env` merge so an `env` entry can never override them:

| Variable | Value |
|---|---|
| `TP_RUN_ID` | the run's ULID (26 Crockford characters) |
| `TP_RUN_DIR` | absolute `.tp/runs/$TP_RUN_ID` — logs and escalation records |
| `TP_ROUND_DIR` | `.tp/rounds/<dir>/<base>/$TP_PHASE-r$TP_ROUND`, keyed by the **cycle** rather than the run, so a round survives a driver death; `<dir>` is the task file's directory relative to the project root, empty for a task file at the root (v1.12.0), so two same-base task files in different directories never share a round |
| `TP_FILE` | the resolved task file, so a child works the target the driver resolved |
| `TP_UNIT_ID`, `TP_UNIT_KIND`, `TP_UNIT_SEQ` | the unit's id, kind and attempt sequence |
| `TP_PHASE`, `TP_ROUND` | the cycle's phase and round |
| `TP_UNATTENDED` | `1` |

`TP_ROUND` and `TP_ROUND_DIR` are **unset** — not empty — when the oracle reports `round` null (the
`implement`, `decompose` and `release` phases).

The `tp done` child the driver spawns for a main-branch close (v1.26.0) also carries
`TP_GATE_MAIN_SLOTS` (the run's `gate-slots/` directory) and `TP_GATE_MAIN_TIMES` (its
`gate-main-<id>.json` time file), which make its gate the main gate of "Gate slots". A unit's own
gate finds its slots from `TP_RUN_DIR` and `TP_UNIT_SEQ`.

### The `runner` field

`runner` takes one of three shapes, told apart by their JSON alone: a **built-in template name**
(string), a **runner object** (an object carrying `cmd`), or a **per-kind map** (any other object,
dispatching each unit kind to one of the first two, with a `default` key covering the rest). An
object carrying both `cmd` and `default` is a runner; one carrying neither is a map. A map missing
`default`, or a runner object missing `cmd`, is a usage error.

| Runner-object field | Meaning |
|---|---|
| `cmd` | executable to spawn |
| `args` | argument template; placeholders `{prompt}`, `{max_budget_usd}`, `{unit_id}`, `{unit_kind}`, `{log_path}` |
| `env` | extra environment for the child, merged over the parent's |
| `spend_key` | dot path to the cost field in the runner's final log line; optional |

Two templates ship by name. `claude` is `claude -p {prompt} --output-format stream-json --verbose
--permission-mode auto`, with `--max-budget-usd {max_budget_usd}` appended **only** when the resolved
`run_max_unit_budget_usd` is non-zero (0 omits the pair rather than passing a literal 0), and
`spend_key: total_cost_usd`; it also appends `--agent <name>` per unit kind — `tp-implementer` for
`implement`, `tp-reviewer` for `review-role`, `tp-auditor` for `audit-role` and `task-audit-role` —
and none for the record kinds (`task-audit-record` included), resolve, decompose and fix kinds. `opencode`
is `opencode run {prompt}`, with no budget flag and no `spend_key`, so `cap-budget` is inert for it.

`{prompt}` expands to a fixed per-kind instruction the driver owns: run this unit's `brief_command`,
do that one unit, stop. The driver never executes `brief_command` itself and never reads its output.
A placeholder the driver cannot resolve is a usage error (exit 2) raised before any child is spawned.

**Spend.** After a child exits the driver reads one number from the final line of that unit's log —
`spend_key`, or `total_cost_usd` for `claude`. A runner declaring none reports `spend_usd: null` for
its units and `run_max_budget_usd` is inert for them, reported once at run start rather than
silently. Under a per-kind map the cap accrues only the reporting kinds.

`TP_RUNNER_SEAM` is the test seam: its value is the `cmd` of a runner object whose `args` are
`["{unit_kind}", "{unit_id}", "{log_path}", "{max_budget_usd}"]` and whose `spend_key` is
`total_cost_usd`. It outranks every layer including a CLI flag, and the driver reads it from its own
environment at start, never from a child's.

### `TP_UNATTENDED` — user-only decisions fail closed

`tp run` sets `TP_UNATTENDED=1` for every child. The mode is active when the variable is present,
non-empty and not `0`. Under it the decisions reserved for the user stop being available to the
agent:

| Attempt | Result |
|---|---|
| `tp done --skip-gate` (and its other sinks: a `--batch` row's `skip_gate`, `tp close --skip-gate`) | exit 2, hint naming it a user-approved decision and pointing at `tp escalate` |
| `tp set --workflow review_max_rounds=` / `audit_max_rounds=` **above** the resolved value | exit 2, same shape |
| `tp set --workflow run_max_*=` **above** the resolved value | exit 2, same shape |
| `tp set --workflow found_max=` **above** the resolved value, or `0` over a non-zero one, at either layer (v1.31.0) | exit 2, same shape, escalates under `--decision raise-found-cap` |
| a task-graph write from a run unit — `tp add` (`--bulk` too), `tp import`, `tp set depends_on` (`--bulk` too) from any unit kind but `decompose`, and `tp found settle` from any unit kind (v1.31.0) | exit 2 before any input is read, the hint naming `tp found add`. The fence keys on the unit kind: it holds under `tp run` only, with both `TP_UNATTENDED` and a non-empty `TP_UNIT_KIND` set, and a hand-run session outside a run keeps every one of these commands |
| `tp import --force` | exit 2, same shape |
| accepting a finding without a change — `wontfix`/`duplicate` on a critical or high review finding, or on any audit finding, at `--resolve` or `--resolve-all`, or carried in by a row that arrives at `--record`/`--record-inbox` already resolved so (v1.29.4) | exit 2, escalates under `--decision accept-finding`; `fixed` is not fenced, nor is `tp audit --record` carrying an earlier acceptance forward (see Dispositions) |
| `--force` on a `tp ground`/`tp review`/`tp audit` emission that would discard an unrecorded round, and `tp epic review <slice> --discard` | exit 2, escalates under `--decision discard-emission`: sibling role units grade one emission concurrently |
| `tp review <spec> --rewritten` whose cut holds an unresolved blocking review row (v1.16.0) or audit row (v1.18.0) | exit 2, `--rewritten would cut N unresolved blocking finding(s), which then stop blocking with neither a fix nor an acceptance; …`; the hint names the first row's `--resolve` (for an audit row, its acceptance) and escalates under `--decision rewrite-past-blocking`. An epoch that cuts no such row is not fenced |
| `tp set --workflow runner=` / `tp set --local notify_cmd=`, at **any** layer | exit 2, `names a command the driver executes and cannot be set under TP_UNATTENDED, at any layer` |
| a change of `quality_gate` — **any** `tp set --workflow quality_gate=` write, at either layer; at `tp import`, `tp init --quality-gate` and `tp config --extract`, a write that **changes the gate that resolves** (carrying the current gate forward passes) | exit 2, `<what> changes the quality gate every close runs, which is a user-approved decision refused under TP_UNATTENDED`; the hint names that sink's own exit and escalates under `--decision skip-gate`, since a rewritten gate is a skipped one |
| a write of `audit_converge_on` that relaxes the audit gate (v0.37.0) — at `tp set --workflow`, `tp import` and `tp config --extract`, one that **changes the resolved value to `blocking`**; at `tp set --workflow --project`, **any** write of `blocking` | exit 2. The three change-rule sinks say `<what> changes the resolved audit_converge_on from <before> to blocking, which relaxes the audit gate and is a user-approved decision refused under TP_UNATTENDED`; the `--project` sink names no resolved value and says `<what> writes blocking into the layer every base resolves through, including bases tp cannot enumerate; blocking is the value that relaxes the audit gate, …`. Each hint names that sink's own exits and escalates under `--decision audit-converge-on` |

The cap comparison is against the currently **resolved** value; an equal or lower value is accepted
and exits 0, since lowering a budget cannot manufacture convergence. The exception is `0`, which
means *disabled* for both budget fields rather than *lowest*: setting either to 0 while the resolved
value is non-zero is a **raise** and is refused, while setting 0 where 0 already resolves is
accepted. Under the variable the fence applies to
every write path a fenced field has.

**`audit_converge_on` is fenced under `TP_UNATTENDED=1` at all four write paths, and the rule differs
by sink (v0.37.0).** At `tp set --workflow`, `tp import` and `tp config --extract` it is a **change
rule**: the refusal fires when the write moves the **resolved** value — task override > project
config > built-in — to `blocking`, and only then. So an `import` carrying an already-resolved
`blocking` forward passes (nothing changes); a write of `all` never trips it (`all` is the default
and the only value that tightens the gate); and writing `all` first and `blocking` second is refused
on the second write, so there is no walk-around. Fencing the *field* or the *value* at `tp import`
instead would refuse every import an opted-in project makes, because `tp import` carries the existing
block forward.

At `tp set --workflow --project` the rule is the **value**: a `--project` write of `blocking` is
refused whatever any single base resolves today. That write lands in the layer every base resolves
through, and some of those bases tp cannot enumerate — a task file named with `--file` from outside
the project root, or any base under `vendor/`, `node_modules/`, `.tp/`, `.git/` or a nested submodule,
which the project scan skips by design and without returning an error. Three change-rule
implementations were each falsified by a base their population did not reach, so this sink enumerates
nothing and reads the value alone. Two consequences a unit will notice: the refusal names no base,
because it speaks for all of them at once; and a `--project` write of `all` lands even in a tree
holding a directory the scan cannot read, since `all` can relax nothing. A value rule costs nothing at
this sink because `tp set` names a value rather than carrying state forward, which is the same fact
that makes it unusable at `tp import`.

The fourth sink, `tp config --extract`, is fenced with the other three and evaluated over **every**
base the repository resolves: the hoist changes resolution for every context that had no task-level
override, and it is prospective — after the hoist the next `tp init`/`tp import` writes an empty
workflow block that resolves `blocking` from the project layer, with no fenced write ever occurring.
`--force` does not exempt it.

The refusal names the exits **its own sink has** and the condition selecting each — three at
`tp import`, two at `tp set` (either layer) and at `tp config --extract` — because a unit
reading only "refused" stops a run over an authoring error one edit fixes, while a unit that meant
the relax and reads only the authoring exits writes the resolved value back, passes, and silently
reverts an operator-approved `blocking`. The authoring exits differ by sink: at `tp import` the
document is the fix (omit its top-level `workflow` key to carry the current block forward, or write
`"audit_converge_on": "<resolved>"` into it); at `tp set` and `tp config --extract` the write *is*
the change, so the exit is not to make it. `tp escalate --decision audit-converge-on` is reserved
for a unit that **intends** the relax — escalating an authoring error stops the run for a decision
that does not fix the document, and the next unit regenerates the same document and is refused
again.

This is a fence, not a sandbox: the refusals are enforced at tp's own CLI and the plugin's
`PreToolUse` hook denies the file-writing tools a path to the same values. A unit that strips the
variable from its own environment, or edits a config file through a shell, is outside what tp can
prevent — the guarantee is that no unattended unit reaches those decisions through a supported route.

### `tp escalate` — the escalation record

An escalation is a normal, expected outcome, not a crash. `tp escalate --decision <name> --evidence
<text> [--option <text>]…` writes `$TP_RUN_DIR/$TP_UNIT_SEQ-escalation.json` and exits **2**:

```json
{"decision": "raise-review-cap", "unit_kind": "review-role", "unit_id": "implementer",
 "phase": "review", "evidence": "…", "options": ["…"], "at": "2026-01-01T00:00:00Z"}
```

`decision` is one of `skip-gate`, `raise-review-cap`, `raise-audit-cap`, `raise-found-cap`, `import-force`,
`audit-converge-on`, `accept-finding`, `discard-emission`, `epic-done`, `gate-met`, `epic-binding`,
`grant-round`, `rewrite-past-blocking`, `other`; the three epic decisions are the v1.5.0 operator
records (`tp epic done`, `gate --met`, a binding), `grant-round` is v1.7.0's
`tp epic review <slice> --grant-round`, `rewrite-past-blocking` is v1.16.0's `--rewritten` over an
unresolved blocking review row (see Epochs), and `tp epic import` keeps `other`;
`--option` is repeatable and `options` is `[]` when none is given. Outside a run (`TP_RUN_DIR` unset)
the command is a **usage error**, so it cannot be used to fabricate a record.

**The record, not the exit code, is the signal.** The driver spawns a harness, not `tp` itself, so
the harness's exit code need not carry the inner command's. A unit that wrote a valid record stops
the run with `stop_reason: escalation` whatever it exited with, is **not** counted as a failed
attempt, and does **not** set `last_failure`. A unit that wrote none, or one that fails schema
validation, is judged by its predicate and exit code as usual. The record is per unit, so concurrent
siblings never clobber each other; when an iteration produces several, the driver reports the lowest
`seq` and preserves them all. Resuming after an escalation is the operator making the decision and
running `tp run` again — nothing is replayed.

### `notify_cmd`

Invoked on **every non-converged stop**, not on escalation alone. It is exec'd **without a shell**,
split on whitespace, with `TP_STOP_REASON`, `TP_RUN_ID` and — on an escalation — `TP_ESCALATION_PATH`
in its environment. What it did is reported under `notify: {cmd, exit_code, error}`; its own exit code
is reported and changes nothing, so a failing `notify_cmd` never changes the run's `stop_reason`.

### `last_failure`

When a unit exits non-zero, or closes with a failed quality gate, tp records **one** object at
`.tp/last_failure-<key>.json`: `{unit_kind, unit_id, phase, exit_code, summary, at}`. It has two
writers, because the two triggers are visible to different processes:

- `tp done` writes it when the quality gate **it** ran fails, with the gate's own output as
  `summary`, and only when `TP_UNIT_KIND` is set — outside a run it writes nothing, since the
  record's `unit_kind`, `unit_id` and `phase` have no value there.
- the driver writes it when a child exits non-zero, with the failing command and the log path as
  `summary`.

Neither writer ever copies the child's prose. A second failure overwrites it; a success clears it
only when `(unit_kind, unit_id)` matches — id alone collides, since both record kinds are identified
by a round number. It lives outside the run state because it must survive the run that wrote it, it
is git-ignored, and it is **advisory**: its absence never changes which unit runs next. `tp resume`
and `tp brief` surface it when present.

### The plugin

The repository publishes a Claude Code plugin at its root: `.claude-plugin/plugin.json` (identity)
beside the existing `.claude-plugin/marketplace.json`, the existing `skills/tp`, plus `hooks/` and
`agents/`. **The Go binary is not shipped inside the plugin** — a marketplace is a git repository and
cross-platform binaries do not belong in one; installation stays Homebrew and `go install`. The
plugin preflights instead: if `tp` is absent from `PATH` or older than `plugin.json`'s own version,
the `SessionStart` hook fails with the install command rather than degrading quietly.

| Event | Matcher | Behaviour |
|---|---|---|
| `SessionStart` | `*` | preflight `tp`'s presence and version, then inject `tp resume --compact` as additional context |
| `PreToolUse` | `Write\|Edit\|MultiEdit\|NotebookEdit` and codedbpro's `create`/`edit`/`patch`/`replace`/`batch` | deny writes to `.tp-review/` contents, `*.tasks.json`, `.tp/config.json` and `.tp/local.json` inside the session's repository (git's top level from `$CLAUDE_PROJECT_DIR`, else the hook's cwd); a write outside it, such as a fixture under `mktemp -d`, passes, and so does a read-only tool; a `batch` is judged op by op, so one whose ops are all reads passes |
| `PreToolUse` | `Agent` | `hooks/pre-tool-use-agent-claim.sh`: claim the task a brief's marker names for the spawn (see `tp claim --spawn` above) |
| `Stop` | — | `hooks/stop-role-incomplete.sh`: inside a role unit whose findings file fails its predicate and with no escalation record, block **once** with the reason; then `hooks/stop-fill-pool.sh`: `tp pool --stop-hook`, asking a coordinator to land and fill its free slots |
| `SubagentStop` | — | `hooks/subagent-stop-claim.sh`: block a sub-agent's first stop while a task it claimed is neither `done` nor `waiting` (see `tp claims --spawn` above) |

The session hook deliberately does not branch on the matcher (`clear` is not reliably reported on
every client, and an occasionally redundant orientation costs less than an occasionally missing one).
Shell tools are deliberately outside the `PreToolUse` matcher: the denial exists to stop
hand-editing, not to sandbox, and tp's own commands rewrite `*.tasks.json` on every close. The stop
hook is scoped to the role kinds — `review-role`, `audit-role` and `task-audit-role` (v1.22.0), whose
durable write is a file at a path already in its environment — reads `$TP_ROUND_DIR/role-$TP_UNIT_ID.ndjson.part` (it runs inside the
child, before the driver's rename) alongside `$TP_RUN_DIR/$TP_UNIT_SEQ-escalation.json`, consults
`stop_hook_active`, and blocks at most once per unit. **Every hook declares a `timeout` of 10
seconds** and exits non-zero rather than hanging.

`agents/` declares `tp-implementer`, `tp-reviewer`, `tp-auditor` and (v1.31.0) `tp-decider`, the
`decision` unit's agent, carrying **tool restrictions
only** — role content stays in the corpus and reaches the unit through the prompt `tp review`/`tp
audit` already emits. The reviewer and auditor register their own `PreToolUse` allowlist permitting
exactly `$TP_ROUND_DIR/role-$TP_UNIT_ID.ndjson.part` and `$TP_RUN_DIR/$TP_UNIT_SEQ-escalation.json`
and refusing every other path, with a `batch` judged op by op as the plugin hook judges it (both use
`hooks/drop-batch-reads.awk`; without it a hook keeps the whole payload); the implementer registers none, because an implement unit's durable
write is code, and the decider none, because a decision unit has no round directory and its durable
write is the `tp found answer` command. A runner that cannot load a plugin gets no agent definitions and the unit runs without
them: the restrictions are defence in depth, and the durable contract is the brief and the tp
commands the unit runs, which are identical in both paths.

## Phase Management

Use **tags** to organize tasks into phases. No special `phase` field needed:

```json
{"id": "auth-model", "tags": ["phase-1"], ...}
{"id": "auth-api", "tags": ["phase-2"], ...}
```

Then scope commands with `--tag`:
```bash
tp list --tag phase-1           # Only phase 1 tasks
tp ready --tag phase-1          # Ready tasks in phase 1
tp graph --tag phase-1          # Dependency tree for phase 1
```

## Batch Close Details

`tp done --batch` **automatically toposorts** entries by in-batch dependencies before processing. You no longer need to manually order your NDJSON file — tp handles dependency chains, `covered_by` references, and already-done tasks:

```ndjson
{"id":"tests","reason":"All tests pass","gate_passed":true}
{"id":"model","reason":"Model created","gate_passed":true}
{"id":"api","reason":"API endpoint works","gate_passed":true}
```

Even though `tests` depends on `model` and `api`, tp will reorder and close `model` → `api` → `tests`.

Output includes `reordered` (bool) and `skipped` (count of already-done entries):
```json
{"closed": 3, "failed": 0, "skipped": 0, "reordered": true, ...}
```

## Review File Management

You manage findings files yourself. Each emitted prompt carries an **`output_path`** (`<spec dir>/.tp-review/<base>/review-inbox/round-<N>-<role>.ndjson` / `.../audit-inbox/round-<N>-<role>.ndjson`, v1.12.0: the phase's inbox in the spec's own state directory, so no two specs share a role file even when their bases match; the inbox is apart from the recorded rounds, `--record` removes a round's files from it once the round is on disk, and the plugin's write fence lets exactly these names through. The pre-1.12.0 cwd-relative `<phase>-<base>-r<N>-<role>.ndjson` is never read: `--merge` exits 3 on an input in that shape, naming the inbox file to move it to) and names that file in its text, so the merge glob is predictable rather than invented. Inside a `tp run` unit — where `TP_ROUND_DIR` is set — the same field instead carries `$TP_ROUND_DIR/role-<role>.ndjson.part`, the single path that unit is allowed to write and the one the driver renames when it exits 0; the name above is what you get everywhere else. With `--inbox <dir>` (v1.32.0) the field is `<dir>/<phase>-inbox/<base>-<hash>/round-<N>-<role>.ndjson`, absolute, and `--record-inbox` reads there when given the same flag and removes the files it read, and the emptied spec folder, once the round is recorded. The spec folder (v1.34.0) keeps two specs' rounds in flight in one inbox apart, each record reading only its own spec's files: `<base>` is the spec's base name and `<hash>` the first 8 hex digits of the SHA-256 of its path relative to the repository's top level, so two specs with the same base name in different directories get folders of their own. A round whose files sit flat in `<dir>/<phase>-inbox/`, the layout before v1.34.0, is not read: `--record-inbox` exits 3 as for missing files (a task audit exits 1, as for its missing files), and its hint names the spec folder to move them into (for a task audit since v1.36.0). A role that answers its checklist in slices writes `round-<N>-<role>.<part>.ndjson` beside its file (a dot, since role ids hold hyphens), and `--record-inbox` reads every part. Convention:
```
spec/
  feature.md                    # spec (keep)
  feature.tasks.json            # task file (keep)
  feature-r0.md                 # snapshot before round 1 edits (for --diff-from)
  feature-r1-merged.ndjson      # round 1 merged findings
  feature-r2-merged.ndjson      # round 2 merged findings
```

**Cleanup after review converges**: Delete review artifacts (snapshots `*-r0.md`, `*-r1.md`, etc. and findings `*.ndjson`). Keep the spec `.md` and task file `.tasks.json`.

**Injection caps**: an injected source file is capped at 8000 bytes (50000 bytes across all files), cut on a rune boundary under a marker naming the bytes kept and the file's size, and a single emitted prompt is capped at 60000 chars.

## Workflow Fields (v0.23.0)

| Field | Type | Default | Range | `tp set --workflow` |
|-------|------|---------|-------|---------------------|
| `quality_gate` | string | `""` | — | settable at both layers, attended only; at the task layer `quality_gate=` removes the override (reply `"removed": ["quality_gate"]`) rather than storing an empty gate. Switching a spec's gate off is `--skip-gate` with a recorded reason |
| `gate_timeout_seconds` | int | 600 | 30-3600 | settable |
| `lock_timeout_seconds` | int | 5 | 1-60 | settable (§12.1: write-lock retry/backoff window; timeout exits 4) |
| `checks` | array of `{class, cmd}` | `[]` | — | settable (replace semantics). A check exits 0 when it passed and 1 when it found violations; anything else — 2 or higher, 126/127, a signal, a start failure, a timeout — could not run and is reported `ran: false` in `mechanical_checks`. A prompt suppresses a class only when its check reported `ran: true` in that emission; with no task file resolving no check runs, so nothing is suppressed. A check runs at the task file's repository root and reads the spec it grades from `TP_SPEC` (v1.20.1): relative to that root when the spec lies under it, absolute otherwise; an inherited `TP_SPEC`/`TP_ROUND` is dropped first, and with no spec `TP_SPEC` is unset, never empty |
| `task_audit_roles` | array of role ids | `[]` | distinct kebab-case ids | settable (replace semantics; exit 2 on a non-array, a duplicate or `spec-coverage`). Code roles that audit each task's own files after it closes (v1.22.0, spec/1.22.0-measurements.md); never spec-coverage. A close stamps the task's managed `task_audit_owed` with the resolved list; `tp reopen` clears it |
| `review_clean_rounds` | int | 2 | 1-10 | settable |
| `audit_clean_rounds` | int | 2 | 1-10 | settable |
| `review_converge_on` | string | `blocking` | `blocking`\|`all` | settable (a review round is **clean** when no surviving finding is critical/high under `blocking`, or when no finding survives under `all`; the same rule says which unresolved carried row blocks convergence, see Review convergence; audit never reads it) |
| `audit_converge_on` | string | `all` | `blocking`\|`all` | settable, and the one **fenced under `TP_UNATTENDED`** — by a change rule at `tp set --workflow`, `tp import` and `tp config --extract`, and by a value rule at `tp set --workflow --project` (v0.37.0; an audit round is **clean** when it has no non-`PASS` row under `all`, or when no non-`PASS` row carries a blocking severity under `blocking`; review never reads it) |
| `review_max_rounds` | int | 3 | 0-50 | settable (0 = no cap); at the cap the loop is done once every finding of the latest round carries a disposition and no unresolved blocking row is carried |
| `audit_max_rounds` | int | 3 | 0-50 | settable (0 = no cap); as `review_max_rounds` |
| `found_max` | int | 5 | 0-100 | settable (v1.31.0; the found tasks one spec's task file may ever hold, see [Found Tasks](#found-tasks-v1310)). **0 is uncapped**, as for `review_max_rounds` and `audit_max_rounds` — not as for every `*_max` field: `run_max_units` and `run_max_parallel` take no 0. Raising it, or setting 0 over a cap, is the operator's (`raise-found-cap`), fenced under `TP_UNATTENDED`; lowering it is free |
| `run_max_units` | int | 100 | 1-10000 | settable (v0.35.0; `tp run` cap) |
| `run_max_wall_clock_seconds` | int | 28800 | 60-604800 | settable (v0.35.0) |
| `run_max_budget_usd` | number | 0 (disabled) | 0-10000 | settable (v0.35.0; decimal dollars) |
| `run_max_unit_budget_usd` | number | 0 (flag omitted) | 0-1000 | settable (v0.35.0; decimal dollars, passed to the runner's own budget flag) |
| `run_max_unit_retries` | int | 1 | 0-5 | settable (v0.35.0; a unit is attempted `1 + this`) |
| `run_max_parallel` | int | 1 | 1-8 | settable (v1.19.0; the slots of `tp run`'s implement pool, the units it runs side by side, see Implement pool; raising it is the operator's, fenced under `TP_UNATTENDED` like the other caps) |
| `run_max_parallel_gates` | int | 0 (no cap) | 0-8 | settable (v1.26.0; the most quality gates a `tp run` runs at once, the main-branch gate included, see Implement pool, "Gate slots"; raising it, or setting 0 over a cap, is the operator's, fenced under `TP_UNATTENDED` like the other caps; lowering it is free) |
| `worktree_setup_cmd` | string | unset | any command string | project layer only (v1.24.0): `tp set --workflow --project worktree_setup_cmd=<command>`; the task-level setter exits 2, a task file's value is a `tp validate` error and `tp import` refuses it, under `TP_UNATTENDED` both setters exit 2, and `tp config --resolved` reports it as `project` or `default`. Runs in each implement pool worktree before its unit, see Implement pool |
| `runner` | string or object | `"claude"` | built-in name, runner object, or per-kind map | **not a `tp set --workflow` field** (`unknown workflow field`, exit 2) — hand-written under `workflow` in `.tp/config.json` or a task file |
| `notify_cmd` | string | unset | any command string | **not a `tp set` field of any form** — hand-written at the top level of `.tp/local.json` |

The seven `run_max_*` fields resolve through the normal precedence and are settable with
`tp set --workflow` and `tp set --workflow --project`. `runner` and `notify_cmd` are the two
exceptions, and both name a command the driver executes, so neither has a setter:

- `runner` is read from a `workflow` block — a task file's or `.tp/config.json`'s — and
  `tp config --resolved` reports it as `{value, source}` like any other field (`project` /
  `override`). A `runner` key at the **top level** of `.tp/config.json` is ignored with
  `warning: unknown top-level key: runner`.
- `notify_cmd` is per-operator rather than per-project and is read from `.tp/local.json` **only**,
  as a top-level key; `tp config --resolved` reports `source: "local"`. Put it under a `workflow`
  block instead and it is ignored with `warning: unknown workflow key: notify_cmd`.
- Both are fenced under `TP_UNATTENDED` at **every** layer (not just above the resolved value):
  `tp set --workflow runner=…` and `tp set --local notify_cmd=…` exit 2 with
  `names a command the driver executes and cannot be set under TP_UNATTENDED, at any layer`.
  `worktree_setup_cmd` is a third such command and is fenced the same way, though attended it has a
  project-layer setter.
- `TP_RUNNER_SEAM` is a test-only override of `runner` that outranks every layer including a CLI flag.

**The two converge-on fields are twins with deliberately opposite defaults (v0.37.0).**
`review_converge_on` defaults to `blocking`; `audit_converge_on` defaults to `all`, which is the
behaviour tp shipped before the field existed. The vocabularies do not overlap and neither field is
read by the other phase: review grades `critical`/`high` as blocking, audit grades `error` — plus
**any severity tp cannot grade**, which is treated as blocking rather than ignored, so a row with
`severity: null`, an absent key, a non-string value or a string outside the enum keeps a round from
being clean under `blocking`. `severity` on an audit row is self-declared and nothing on the audit
path validates it, which is why the default is not `blocking`.

An audit round is graded under the policy it was **recorded with** (stored as `converge_on`), so
setting the knob governs rounds recorded *after* it is set, in both directions: a round recorded
under `blocking` keeps `clean: true` when the knob returns to `all`, so one approved round of
`blocking` relaxes that cycle's streak permanently — re-record the round to undo it. Dispositions
are read live, as on the review side: an evidenced `wontfix`/`duplicate` written after the record
clears its round, and the next `--record` carries it forward while its file is unchanged (see
Dispositions). `role_streaks[].open`, `consecutive_clean` and `spec_coverage_clean_rounds` stay
severity-blind, so under `blocking` a round can record `clean: true` beside a non-zero `open`.

The field only saves rounds when it resolves before audit round 1, so decide it from the previous
cycle's severity mix. `by_severity` is not persisted; count it over the recorded rounds (the glob
leaves out the raw per-role files in `audit-inbox/`, which would double-count):

```bash
python3 -c 'import json,sys,collections;print(collections.Counter((r.get("severity") if r.get("severity") in ("error","warning","info") else "unrecognised") for f in sys.argv[1:] for l in open(f) if l.strip() for r in [json.loads(l)] if r.get("status")!="PASS"))' <spec-dir>/.tp-review/<previous-version>/audit-round-*.ndjson
```

Read the `error` column, not the round saving: on tp's own cycles `blocking` would have converged
rounds earlier and shipped over an `error` row raised after the point it halted. Take `blocking` per
cycle with those numbers in front of you, never as a standing default.

Illegal values are refused at both ends with the same hint as `review_converge_on`
(`must be one of: blocking, all`): a bad literal at a write sink is a **usage error (exit 2)**, and a
bad value already stored, reaching `tp audit --record`/`--status`, is a **validation error (exit 1)**.
The four write paths are `tp set --workflow`, its `--project` form, `tp import` and
`tp config --extract`; all four are fenced under `TP_UNATTENDED` — by the change rule at
`tp set --workflow`, `tp import` and `tp config --extract`, and by a value rule at the `--project`
form, both described in [`TP_UNATTENDED`](#tp_unattended--user-only-decisions-fail-closed) — and an
attended operator writes `blocking` at any of them with no refusal.

Out-of-range `tp set --workflow` writes are rejected with exit 1. Out-of-range values in a hand-edited task file fall back at read time (`gate_timeout_seconds`→600, caps→0, uncapped) and `tp validate` warns.

These are the **defaults** a project-level `.tp/config.json` supplies and a task file's `workflow` block overrides — see [Project Configuration](#project-configuration-v0240). `tp set --workflow --project <field>=<value>` writes to the project config instead of the task file.

## Project Configuration (v0.24.0)

A repo-root `.tp/` directory holds workflow policy shared across every spec, so multi-spec repos keep one source of truth instead of copying policy into each `<base>.tasks.json`.

| File | Tracked? | Holds |
|------|----------|-------|
| `.tp/config.json` | commit to VCS | workflow **defaults** (same fields as the table above) |
| `.tp/local.json` | git-ignored (auto) | `active` task-file pointer + CLI flag `defaults` |
| `.tp/.gitignore` | commit (auto-written) | ignores `local.json`, `locks/`, the run artifacts (`run-*.json`, `runs/`, `rounds/`, `last_failure-*.json`) and the epic review inboxes (`epic-review/*/inbox/`, v1.7.0); tracks `config.json` |

**Discovery**: walk up to the first `.git` boundary; the `.tp/` there is the project config (single deterministic anchor). The walk starts from the **task file's directory** whenever a command has a task file (`--file`, `TP_FILE`, the active pointer, auto-detection, or for review and audit the task file beside the spec), and from the working directory only when it has none (v1.12.0; before, always the working directory, so `--file` naming another tree's task file ran this tree's `quality_gate`, caps and checks against it). The `.tp/local.json` the `active` pointer and the flag `defaults` come from stays the working directory's, since it is read to find the task file; `notify_cmd` follows the task file. The role corpus is found from the spec's directory, as before. A `config.json` that exists but cannot be read or parsed is an **error (exit 3)** on every command that uses the project layer, never "no project config".

**Project root and work in the tree (v1.12.0).** A task file's **project root** is the directory holding the project `.tp/` discovery stops at; with none, the git top level; with neither, the task file's own directory. A `.tp/` is a **project** `.tp/` when it is empty or holds anything beyond what a lock or a run writes as a side effect (`.gitignore`, `locks/`, `rounds/`, `runs/`, `run-*.json`, `last_failure-*.json`), recognised by name whatever the `.gitignore` says: one that exists only because such a write needed somewhere to put its files is skipped by discovery and never becomes a root. That includes the nested `.tp/` tp 1.11's locks left beside a task file outside a repository (`docs/.tp/` with `.gitignore` and `locks/`), which can be deleted. Inside a repository those writes land in the root's `.tp/`; outside any repository and project they write no `.gitignore`. With no project `.tp/` and no repository at all, **the first deliberate write decides the root**: `tp init` writes `.tp/.gitignore` and, there only, an empty `.tp/config.json` (`{}`, no setting) in the working directory it runs from (the directory above `docs/` for `tp init docs/spec.md`), and every task file below it then belongs to that project; a task file no such write anchors is its own directory's.

A **mode** whose work happens in the working tree exits **3** (a file error: the task file belongs to another project) when the task file it resolved, by its own rule, has a project root other than the working directory's, with a hint naming the directory to run it from. The tree modes are `tp done`, `tp close`, `tp commit`, `tp import`, `tp run` and `tp run --dry-run` (its next units come from the oracle, which reads the working tree's git status), `tp review`'s emission, `--perspective`, `--verify` and `--record` (it runs the registered checks), `tp audit`'s emission (refused before changed-file detection), and any registered check wherever it runs. For a review or audit with no task file the spec itself is what is compared. Modes that read only the task file and its state work from outside: `tp status`, `tp show`, `tp list`, `tp plan`, `tp next`, `tp resume` (which then classifies the task file's tree), `tp config`, `tp run --status`, `tp review --status`/`--merge`/`--resolve`/`--resolve-all`/`--report`, `tp audit --status`/`--record`. Every mode is placed in `internal/cli/command_sides.go`; one test fails on a mode left unplaced, and another drives every tree mode with a foreign task file every way it can be given one (a positional spec, `--file`, `TP_FILE`, the active pointer).

**Resolution (resolve-at-read)** — effective value per field, highest layer wins. **The chain differs
by field kind**, and conflating them has cost two specs a review round each:
```
workflow fields   task-file workflow override  >  .tp/config.json  >  built-in default
output defaults   CLI flag  >  environment  >  .tp/local.json  >  built-in default
```
No workflow field has a CLI flag or a `TP_<FIELD>` environment layer: `internal/engine/configresolve.go`
merges exactly two layers over the default for every one of them. Output defaults such as `no_color`
do have both, which is why the upper two rows exist at all.
A field in a task file's `workflow` block counts as an override only when present (absent ≠ zero). `checks` uses replace semantics (the winning layer's array wins whole).

| Command | Purpose |
|---------|---------|
| `tp config --resolved` | annotate each setting with `{value, source}` (source ∈ override/project/local/default/…) |
| `tp config --extract --dry-run` | print the extraction plan without writing |
| `tp config --extract --force` | merge into an existing `.tp/config.json` |
| `tp set --workflow --project <f>=<v>` | edit a project-level workflow field (flock, range-validated) |

**Negating flags** override a `defaults` entry for a single run: `--no-compact`, `--no-quiet`, `--color`. Precedence for `no_color`: `--color`/`--no-color` > `NO_COLOR` env > `defaults.no_color` > TTY detection.

Malformed `.tp/config.json` or `.tp/local.json` aborts with exit 3 and a repair hint; unknown keys and out-of-range values warn (to stderr) and fall back.

**`panel.language`** (v1.33.0): `{"panel": {"language": "tr"}}` in `.tp/config.json` sets the language
of the Claude Code plugin's panel, `en` or `tr`. tp acts on nothing in the block; it names an unknown
key or another language, in key order, and leaves it out, and its own writes of the file
(`tp set --workflow --project`, `tp config --extract`) keep the block as it is. Absent, the panel
follows Claude Code's language setting, then the system locale, then English.

**`epic.threshold_placeholder`** (v1.8.0): a top-level `epic` block in `.tp/config.json`,
`{"epic": {"threshold_placeholder": "<Go regexp>"}}`, sets the pattern that marks a gate threshold as
a placeholder (`gate-threshold-unwritten`, `operator.threshold_rewrites`, the export's
`milestones[].state.threshold`). Absent or empty, the default applies:
`(?i)^(?:\[[^\[\]]*\]|<[^<>]*>|TBD|TODO|TBC)$`, matched against the trimmed threshold. An unknown key
in the block, or a value that is not a string, warns and is ignored. `tp config` prints
`epic: {threshold_placeholder}`, the effective pattern, beside `workflow`, `--resolved` as `{value,
source}` with `source` `project` or `default`, and `tp config --extract` keeps the block. A pattern that
does not compile is refused by `tp validate --project` alone (exit 1, naming the key and the compile
error); `tp epic lint`, `ready`, `status` and `export` print one warning naming the key on stderr and
fall back to the default, and `tp config` warns that the project's pattern does not compile and prints
the default, `--resolved` with `source` `default`. When `.tp/config.json` cannot be read, `lint`,
`ready` and `status` warn and fall back too; `tp epic export` exits 3.

## State Directory (`.tp-review/`)

tp owns the review/audit round lifecycle in `<spec-dir>/.tp-review/<spec-base>/`:

| File | Content |
|------|---------|
| `state.json` | Round index: `{spec, review_rounds: [...], audit_rounds: [...], task_audits: [...], epochs: [...]}` (`task_audits` absent until the first task audit is recorded, `epochs` until the first `--rewritten`) |
| `snapshot-round-<N>.md` | Byte copy of the spec at round N prompt generation |
| `review-round-<N>.ndjson` | Recorded review round N findings |
| `audit-round-<N>.ndjson` | Recorded audit round N results |
| `snapshot-ground-round-<N>.md` | Byte copy of the spec at ground round N emission |
| `floor-ground-round-<N>.txt` | The floor index that emission derived from that snapshot |
| `ground-round-<N>.ndjson` | Recorded ground round N dispositions |
| `audit-inbox/round-<N>.pools.json` | Each code role's file pool and listed `file_check` ids at audit round N emission, removed at `--record` (v1.15.0); a wontfix the round carries without asking stays in its role's pool and is listed under `carried` (v1.32.0) |
| `audit-inbox/round-<N>.merged.ndjson` | The rows `tp audit --record-inbox` merged from round N's role files, removed with the round (v1.32.0) |
| `task-audit-<seq>.ndjson` | Recorded task audit seq's rows (v1.22.0) |
| `task-audit-inbox/batch-<seq>.json` | Task audit seq's frozen emission, removed at `--record-inbox` |
| `task-audit-inbox/round-<seq>-<role>.ndjson` | One role's file for task audit seq, outside a run |

Each round entry is `{round, findings, clean, recorded_at, file, spec_hash, hash_scheme}`, and an audit round recorded after its emission adds `graded` (v1.15.0, see the Audit JSON Schema). `spec_hash` is `sha256:<hex>` of the text the round read and powers the staleness rule; `hash_scheme` names which text that is — `snapshot`, the round's own emission snapshot, or `no-emission`, no snapshot on disk at record time, so the hash is of the spec file and names text no prompt read. Both markers are written from v1.2.2; a round recorded before them carries none and keeps the meaning it was written with, the spec as it stood at record time. Staleness compares the current spec against the last recorded round that read text, skipping `no-emission` rounds; where no round of the phase ever read text the spec is stale whatever it holds, since a record clears staleness only through the snapshot of its own emission. Such a `--record` is still accepted, and says on stderr why `spec-stale` stays and that `tp <phase> <spec>` emits the round that binds to the text. An unmarked round from before v1.2.2 counts as one that read text, so a history converged before the markers stays as it was. tp writes `snapshot-round-<N>.md` **atomically** (write to a `.tmp` then rename) when round N begins (prompt emission) and `review-round-<N>.ndjson`/`audit-round-<N>.ndjson` when the round is recorded; a snapshot with no round file means a round was started and never recorded, and `--status` reports it as `in_flight_round: N` (`tp resume` then points at `{action:"record-round", round:N}`). Re-emitting an unrecorded round is idempotent while the spec is unchanged; if the spec changed since the emission, `tp ground`, `tp review` and `tp audit` exit 3 naming the round and the files they would overwrite, and `--force` discards the emission (exit 2 under `TP_UNATTENDED`). A refused `--role` writes nothing to the state directory. A snapshot that is present but unreadable aborts `--record` with exit 3, naming the round, the snapshot path and the way out: remove or repair it, then re-emit the round and record its findings — the recorded hash is that snapshot's, so tp does not guess the spec file in its place. A directory holding round files with no `state.json` aborts state-reading commands with exit 3 and a `repair or delete <path>` hint — that index referenced recorded history, and tp never rebuilds over it. A directory holding only snapshots is the in-flight window between emitting a round and recording it: nothing was ever recorded there, so the next `--record` rebuilds the index rather than refusing.

**Epochs (v1.14.0).** `tp review <spec> --rewritten "<evidence>"` appends `{after_review_round,
after_audit_round, after_task_audit, evidence, at}` to `epochs` (`after_task_audit` since v1.22.0,
omitted when 0: the count of task audits recorded, all of which the epoch cuts). Each position is, per phase, the number of the last
recorded round that read an older text than the spec now holds — a round whose `spec_hash` differs
from the spec's, or whose `hash_scheme` is not `snapshot` (an unmarked or `no-emission` round, whose
reading cannot be established) — and never less than the newest earlier epoch's position for that
phase; rounds over the current text stay uncut. A spec reverted to an earlier text cuts the rounds
that read that text the first time too, since the position is one number per phase. The evidence is
kept verbatim and `at` is the RFC 3339 UTC time. Each phase's rounds numbered at or below the newest
epoch's position stop feeding the lists of earlier findings an emission carries: the review carry
list (`UNRESOLVED`/`ACCEPTED findings from previous rounds`), the regression pass's fixed findings
(and with them `tp run`'s regression unit), the audit Prior Round block, the audit acceptance carry
at `--record`, and `scripts/audit-round-prep.py`, which exits 2 `round-before-epoch`. Nothing
recorded changes and no disposition is written; staleness and the round cap read every recorded
round as before, and so do the mechanize candidates, `--report`, the exports and the audit role
streaks the ship rule reads. Review convergence reads the trailing clean rounds over every round and
the carried set (Review convergence, below) over the rounds after the epoch only, so a row the epoch
cuts stops blocking unless a role raises it again. `--status` in both phases reports `epochs` when
there is one, and keeps it under `--compact`. The mode writes `state.json` only and reads the task
file's side (no working tree). It exits 2 with blank evidence, with no recorded round in either
phase, and when the epoch would cut nothing — in both phases every recorded round already read the
current text or was cut by an earlier epoch, which is also a second `--rewritten` in a row. It exits
3 with a round of either phase in flight: the hint names that round's record, after which
`--rewritten` keeps the round if it read the current text, and its `--force` discard as the
operator's decision when the round's snapshot is not the spec. It refuses `--force`, `--no-state`,
`--docs-path`, `--test-path` and every other mode's flags with exit 2. `--rewritten` run
concurrently with an emission of either phase is unsupported: an emission takes no state lock, so
the in-flight check can race it.

**An epoch past a blocking row is the operator's decision (v1.16.0).** When the review rounds the
epoch would cut hold an unresolved blocking row of the carried set, the epoch is
`rewrite-past-blocking`: under `TP_UNATTENDED` it exits 2 and writes nothing, its hint naming the
first row's `--resolve` (if the rewrite fixed it) and `tp escalate --decision rewrite-past-blocking`.
By hand it runs, as accepting a finding by hand does — the person running it is the operator — and
says so on stderr; the payload adds `cut_blocking` (the count) and `cut_blocking_rows` (the first 5,
each `{round, file, index, severity, location, finding}`). No flag is asked for: `--force` stays the
discard of an unrecorded emission, which an epoch never is. An epoch whose cut holds no unresolved
blocking row is the ordinary mode, unattended too.

**Review convergence (v1.16.0).** The *carried set* is what the next review emission lists under
`UNRESOLVED`/`ACCEPTED findings from previous rounds` and as `RESOLVED (fixed)`: the rows of the
rounds after the newest epoch, each finding — its category, location and the first 80 bytes of its
text — taken at its **latest** occurrence, so a row fixed in a later round is not held open by an
earlier copy, and two findings at one location stay two rows. A carried row is graded at the
**highest** severity among its occurrences since its last resolving disposition, so a later copy
graded lower does not downgrade it; the prompt tags it with that severity. A carried row is
*resolved* when its disposition is `fixed`, *accepted* when it is `wontfix`/`duplicate` with
evidence, and *unresolved* otherwise — no disposition, or an acceptance with blank evidence. A fix is
*verified* once a review round numbered above the disposition's `resolved_after_round` is recorded;
a disposition with no recorded order counts as verified if a round later than its row's round is
recorded. A fix resolved after a later round was emitted stays unverified until a round emitted
after the resolution is recorded: the later round's prompts list the carried row as not to
re-report, so its silence, clean or not, shows nothing about the repair. Below the cap
`next_action` on `--record` and `--status` therefore asks for an earlier round's unresolved carried
rows to be resolved before the next round is emitted or recorded (v1.32.0). The prompt and
convergence read this one set.

A review loop is not converged, and not done at its cap either, while the carried set holds a row
that blocks under `review_converge_on` (critical, high or ungradable under `blocking`; any under
`all`) and is unresolved — the roles are told not to re-report it, so their silence is not its
disposition — or is fixed and not yet verified. `--status`, `--check`, `--record`, the emission's
`review_loop` (its `convergence` says so), `tp import`, the budget refusal, `tp resume`, `next_action`
and `tp export` all read it. `--status` and `--record` then report:

| Field | What it holds |
|---|---|
| `carried_blocking` | the count of every blocking carried row, the whole predicate |
| `carried_fixed_unverified` | how many of them are fixed and await a verifying round; absent at 0 |
| `carried_blocking_rows` | the first 5 of them **from rounds before the latest**, each `{round, file, index, severity, role, location, finding, state}`, `role` when the row names one; `file` is the round file `--resolve` takes and `state` is `unresolved` or `fixed-unverified`. The latest round's own rows are that round's to dispose of, so the list can be empty while the count is not |

All three are absent when there is none and kept under `--compact`; `converged` and `done` are
false. `next_action` names, for an unresolved row, its round and location and then
`tp review <file> --resolve <index> fixed|wontfix|duplicate "<evidence>"` — at the cap
`wontfix|duplicate` only, since a fix needs a round the cap admits only once the operator raises it —
the count of the rest, and an epoch as the way out when the spec was rewritten; for a fix, the next
round (`tp review <spec>`, then `--record`), or at the cap the operator's `raise-review-cap`, never
another `fixed`. Its branches about the latest round also count the carried rows of earlier rounds.
At the cap the refusal's hint is that clause in place of the latest-round hint. A loop the cap ended
after an epoch cut its unresolved blocking rows says so rather than "every finding dispositioned".
`tp export`'s review loop carries `carried_blocking` (the count; absent at 0), and the dashboard's
drawer shows it in place of "converged in round N".

**Dispositions.** `--resolve`/`--resolve-all` write `resolved: {status, evidence, resolved_at}` onto
rows in place, and into a recorded review round file also `resolved_after_round`, the highest review
round recorded or emitted at that moment, which orders a fix against the round that verifies it.
The loop verdict reads the recorded round files, so a resolve into a file no
`state.json` lists reports `recorded_round: false` and says so on stderr. A `wontfix`/`duplicate`
with blank evidence exits 2 in both phases. `tp audit --resolve <role:item_id>` disposes every
non-`PASS` row under the key and reports the count as `disposed`; `tp audit --resolve-all` skips
`PASS` rows. `tp audit --resolve` offers a re-record `next_step` only inside a driver round
(`TP_ROUND`, `TP_FILE`) for an exact copy of that recorded round, where the recorder rewrites it in
place.

**Audit convergence (v1.18.0).** The *audit carried set* holds, per `(role, item_id)` since the
newest epoch, the row of its latest graded round, the worst row of that round under the key
(`--merge` keeps disagreeing rows), graded at the highest severity among its rows since it was last
cleared or accepted. A later `PASS` under the key clears it, with or without a `fixed` disposition;
`fixed` alone clears nothing, and neither does an empty round. `task-` and `file-` ids name their item
whatever the text; a `table-` or `list-` id clears on a `PASS` over another spec text when the `PASS`
round's snapshot holds the row's text at that id, or holds it nowhere (the item was repaired), and when
the item moved, on a `PASS` at the id its text now sits at; a `finding-` id clears only over the same
text. Roles are read trimmed, and a row with no role or item is named by its index. A row blocks when it is not `PASS`, not accepted, and
blocking under the latest round's `audit_converge_on`. While one blocks the audit is not converged
and not done at its cap; `--status`, `--check`, `--record`, the budget refusal, `tp resume`'s
`audit-budget-exhausted` at the cap (below it the next round re-grades, and `next_units` offers it),
`tp run --status`, `next_action` and `tp export` read it, and
`--status`/`--record` carry `carried_blocking` and `carried_blocking_rows` as review does, each row
`{round, file, index, severity, role, item_id, finding, state}`, `finding` being the row's `notes`.
`next_action` names the first row as `<role>:<item_id>`: below the cap, the next round that re-grades
it beside the operator's acceptance; at the cap, the acceptance and `raise-audit-cap`; for a row whose
role the audit panel no longer holds, only the acceptance, since no prompt reaches it; and an epoch
when the spec was rewritten (`rewrite-past-blocking`). Decision and measurements:
`spec/backlog/audit-carried-fail-blocks.md`, `spec/1.18.0-measurements.md`.

**Audit acceptance across rounds.** The next audit prompt's Prior Round block lists every row of the
audit carried set whose latest grade is not `PASS` (v1.18.0; before, the immediately prior round's
non-`PASS` rows), a row graded before the previous round carrying that `round` (a row a task audit
graded carries `task_audit`, its seq, instead), each with its
`disposition` and `disposition_evidence` beside `status` and `changed_since` (measured from the row's
own round): an accepted row (`wontfix`/`duplicate` with evidence) is to be recorded as before if it
still stands, unless `changed_since` is true; a `fixed` row asks for the repair to be verified.
An audit round's `wontfix` whose `evidence_file` is unchanged (`changed_since: false`) and whose item
is on this round's checklist is carried without asking (v1.32.0): its item leaves the checklist, the
prompt lists it under `## Carried: not asked this round`, and `--record` writes its row with the
accepted disposition stamped `carried_from`, counted in `carried` and as graded in its role's pool. A
row whose item is on no checklist this round stays in the Prior Round rows. The record writes a row
for exactly the items the emission carried, the ids its pools file keeps under `carried`, and none
for a round recorded without one; a role whose whole checklist was carried gets no prompt but keeps a
pool marked `unprompted`, for which `--record-inbox` owes no file. A `duplicate`, a task audit's
row, a row citing no file and one whose
file changed are asked as before; a change is a commit since the round, a rename away (renames are
not followed), or an edit in the working tree or index that is not committed yet.
`tp audit <spec> --record` then gives a new non-`PASS` row with no disposition of its own the accepted
disposition its `(role, item_id)` holds on its latest graded row, while that row's `evidence_file` is
unchanged since its round was recorded. The basis is the parent of the commit that added the round
file (its oldest `--follow` add), so a commit landing in the same second as the record is not a
change; a record commit with no parent measures from the empty tree, where every tracked path reads
as changed and nothing carries. Where git tracks no commit adding the round file, or cannot answer,
the window is every commit since `recorded_at` (a row with no `evidence_file` carries until
re-decided).
The `resolved` block is copied with `carried_from` naming the round it was first decided in, the
payload reports the count as `carried` (present at `0`), and `fixed` is never carried.

The three ground artifacts are a separate prefix list: they carry no round entry in `state.json`, a directory holding only them loads cleanly rather than reading as review state with a missing index, and their round numbering is its own sequence. Their formats are in the Grounding section below.

## Spec Frontmatter (`tp:` mapping)

A spec whose first line is `---` may carry a YAML frontmatter block. tp reads only the `tp:` mapping (every other top-level key is ignored) and excludes the whole block from every spec parser while preserving absolute line numbers.

```yaml
---
tp:
  domain: prose          # free string; default "software"; selects & filters the role corpus
  review_roles:          # additive focus override, keyed by role id
    implementer:
      focus: ["appended to the implementer role's focus"]
  audit_roles:
    security:
      focus: ["appended to the security auditor's focus"]
---
```

- `tp.review_roles` / `tp.audit_roles`: each maps a role id to an object whose permitted keys are `focus` (a string array, **appended** to that role's corpus focus at emission, project focus first) and `enabled` (a boolean, v0.32.0). Any other override key is a lint warning — `tp.<field>.<id>.<key> is not a permitted override key (only focus and enabled); ignored`; an override id matching no active role is ignored with a lint warning; the built-in `regression` role accepts no overrides.
- **Per-spec deactivation (v0.32.0):** `enabled: true` is accepted and is a no-op — it does not resurrect a role `domains` removed; a non-boolean value warns (`tp.<field>.<id>.enabled is not a boolean (got %T); ignored`) and leaves the role active; `enabled: null` or a valueless `enabled:` is unset. The deactivated role is named in `skipped_roles` with the reason `disabled-by-spec`, omitted under `--compact` like every other `skipped_roles` entry unless `--role` is passed. Two refusals fire **on prompt emission only** — never under `tp review --record`/`--status`/`--merge`/`--resolve`/`--resolve-all`/`--verify`/`--report`, `tp audit --record`/`--status`/`--merge`, nor `tp review --perspective`, which short-circuits before the corpus is resolved — and each exits 2 before any prompt is emitted or any state is written: the **empty-phase** refusal `every <phase> role is deactivated by this spec: <ids>` (phase rendered from `PhaseReviewers`/`PhaseAuditors`, ids sorted and comma-separated and naming only what this spec deactivated; hint `re-enable at least one role, or remove the enabled: false entries`), and the **`spec-coverage`** refusal `spec-coverage cannot be deactivated: it carries the entire spec-derived checklist` (hint `remove the enabled: false entry for spec-coverage`), which is reported first when a spec trips both. Toggling `enabled` changes the recorded round's `spec_hash` and leaves its `roles_hash` unchanged. An entry whose id matches no active role is ignored with a stderr warning that `--quiet` suppresses but JSON mode does **not**, so a typo'd role id stays visible in a piped, agent-driven run.
- The standalone `tp: lens` block is **retired** (see Role Corpus). A legacy `lens` with no new overrides auto-translates to review-role focus (`lens.all` → every review role except regression; `lens.<id>` → that role) with a deprecation warning; the new form wins when both are present.
- `tp lint --json` reports a `frontmatter` object `{present, lines, domain, lens_roles}`. An unclosed block and malformed YAML are lint errors; an unknown key directly under `tp:` (the known ones are `domain`, `lens`, `review_roles`, `audit_roles`), unknown lens keys, non-list values, disallowed override keys, and unknown override ids are lint warnings. `tp review` and `tp audit` print the same errors and warnings on stderr; on an error the frontmatter is ignored and the defaults apply.

## Role Corpus (v0.25.0)

Reviewer and auditor roles are project-owned JSON files under the repo-root `.tp/` (discovered via the git-boundary anchor, committed to VCS):

- `.tp/reviewers/*.json` — `tp review` roles; `.tp/auditors/*.json` — `tp audit` roles. The phase is inferred from the directory.
- Schema (one shared parser/validator): `id` (MUST equal the filename stem, `^[a-z0-9]+(-[a-z0-9]+)*$`, not the reserved `regression`), `title`, `instructions`, `focus` (string[], optional), `domains` (string[], optional — default: every domain), `context` (`neighbours`, `neighbours-brief` or `dependencies`, optional; read only by `tp epic review`, see Epic Graph), `units` (a non-empty list of `epics`, `gates`, `scope`, optional — default `epics` and `gates`; read only by `tp epic review`) and `purpose` (boolean, optional — default false; read only by `tp epic review`). Any other top-level key is a validation error — tp owns the finding output contract.
- The embedded default auditor prompts changed in v0.31.2 (language-neutral wording). Every eject writes an advisory to stderr — `note: these roles are starting points; rewrite their focus for your project's stack and conventions.` — suppressed by `--quiet` but not by JSON mode; the eject JSON payload keys stay exactly `ejected` and `domain`.

| Command / flag | Meaning |
|----------------|---------|
| `tp init --eject-roles` | Write the default corpus into `.tp/reviewers` and `.tp/auditors` (byte-identical to the embedded prompts) |
| `tp init --eject-roles --domain <name>` | Eject the corpus for a shipped domain (`software`, `prose`); an unknown domain is a usage error (exit 2) |
| `tp init --eject-roles --force` | Overwrite existing role files regardless of validity |

Validation: `tp lint` validates both phases, `tp review` validates reviewers, `tp audit` validates auditors. A malformed or invalid role file aborts the phase-reading command with exit 3 and a `repair or delete <path>` hint (a broken auditor never blocks review — phase independence).

**Overlap fields** (`tp review --merge`/`--report`/`--status`): findings cluster by `(location key, class)`, the location key being the first `§<n>(.<n>)*` token. Each merged finding carries `found_by` (count of distinct diversity reviewer roles) and `found_by_roles` (the sorted set, `regression` excluded). `overlap_report` is a per-role array of `{role, unique, shared, trim_candidate}` — `trim_candidate` is true when `unique == 0 && shared >= 1`.

**`location_clusters` (v0.35.0, `tp review --merge`/`--status`):** the same merged records cut by `location` instead of by `(location, class)`. Roles compose their class slugs independently, so two roles naming one defect almost never collide and the merged count reads as "more to do" — this array says how much of it is one place seen through several lenses. One entry `{location, roles[], severities[], count}` per location key **two or more roles** reported: `roles[]` is the distinct contributing roles sorted (`found_by_roles` where the merge attributed the record, its own `role` otherwise; `regression` and blank excluded), `severities[]` the distinct severities most-severe-first, and `count` the number of merged **records** at that location — not pre-merge rows, since `(location, class)` duplicates have already collapsed. A location every finding of which came from one role produces no entry; the key is always present and `[]` when nothing clusters. It is **reporting only** — convergence arithmetic, the stored `clean` flag and the `--status --check` exit code are untouched — and on `--status` it is recomputed from the latest recorded round at read time, never stored. Being explanatory it is omitted under `--compact` (§8.4).

**`inputs` (v0.35.0, both `tp review --merge` and `tp audit --merge`):** one entry per input file, in argument order — `{path, parsed, skipped}` — beside the existing `input_files` count. A line that is invalid JSON or lacks a required field is warned about on stderr, the warning ending in `<path>:<line>`, and counted in `skipped`; blank and whitespace-only lines are neither parsed nor skipped and never contribute to either number. An input with **at least one content line and zero parsed** makes the merge **exit 1**: the error names each such input with its reasons and lines (the missing fields, invalid JSON), and the hint carries the JSON-format advice only when a line was invalid JSON. A role that emitted a trailing comma per line has every line skipped, so without this the merged set would be silently short one role. A **zero-byte** file stays the documented way a role reports nothing found and keeps exiting 0, so a clean round is unaffected. The zero-parsed rule is identical in both merges, because an unattended driver reads the exit code alone. A line holding only `[]` is a role that found nothing: neither parsed nor skipped at either merge, and dropped before parsing at either `--record`.

**`conflicts` (`tp audit --merge`):** rows sharing `(role, item_id)` collapse only when their verdict — status, severity, disposition status — agrees. Otherwise every row is kept, and each group is listed as `{role, item_id, rows, statuses}` with a stderr warning. The key is absent when every group holds one verdict.

**`by_severity` (v0.37.0, `tp audit --merge`):** a breakdown of the round's **non-`PASS`** rows by severity, beside `by_status` and `by_role`. It is emitted whenever the round holds at least one non-`PASS` row and omitted on an all-`PASS` round — a property of the rows and of nothing else, so it appears under `audit_converge_on: all` exactly as it does under `blocking`, and `--merge` reads no policy (it takes NDJSON inputs and rejects a spec positional). It is decision-critical and **survives `--compact`**, unlike the audit `overlap_report`. Every row lands in a named bucket: `error`, `warning` and `info` key on themselves, and everything else — a string outside the enum, JSON `null`, an absent key, a value that is not a string — keys on **`unrecognised`**. That is the same population the clean predicate blocks on, so `error` + `unrecognised` sums the round's blocking rows and the two cannot drift apart; `""` is deliberately not a bucket. Under `blocking` this is how an agent reading `clean: true` sees what was accepted. The review-side `by_severity` on `tp review --merge` is a different, unconditional field over review severities.

**Acting on a `trim_candidate` (v0.32.0):** a flagged role has **two levers, and they are guarded differently** — pick by whether the role is worthless on this one spec or worthless everywhere.

- **`enabled: false` in the spec frontmatter** removes the role from **one** spec (`tp.review_roles`/`tp.audit_roles`, see Spec Frontmatter above). It is **guarded** by the two emission-only refusals: it cannot empty a phase (`every <phase> role is deactivated by this spec: <ids>`) and it cannot deactivate the `spec-coverage` auditor (`spec-coverage cannot be deactivated: it carries the entire spec-derived checklist`). Both exit 2 before any prompt is emitted or any state is written.
- **Deleting the role file** removes the role from **every** spec and is **not guarded at all** — including for `spec-coverage`: the refusal protects it from a per-spec `enabled: false`, but nothing protects it from file deletion. And deleting the phase's **last** role file removes nothing: an empty phase directory reads as unpopulated, so `ResolveActiveCorpus` falls back to the embedded default corpus and the phase emits the built-in panel instead of no roles. To thin a phase down to one role, delete the others and keep a file.

tp does **not** guard against deactivating a role that has open findings — no refusal, no warning, for either lever. `ReviewRoundClean` evaluates cleanliness per round over that round's rows, so a deactivated role's earlier open findings do not keep a later round from being clean. Resolve or re-triage them before you trim.

**Measuring whether a second model earns its cost (v0.34.0):** `overlap_report` credits a *role label*, and nothing ties that label to the lens axis — so the same instrument measures model diversity. Run one reviewer role on model A in one round and the same role, same prompt, on model B in the next, then read `unique`.

**Scope: rounds recorded at or after v1.1.0.** `--merge` skips a row missing any of `severity`, `finding`, `location` or `evidence`; `evidence` joins that required set in v1.1.0, and nothing before it asked a reviewer for one, so a round emitted earlier will as a rule carry none in any row. Feed `--merge` two such rounds and every content line of both is skipped: `overlap_report` comes back `[]`, and the zero-parsed rule under `inputs` above makes the merge **exit 1** naming both files, so step 3 has nothing left to read. The recipe measures two rounds you run under a v1.1.0-or-later binary; it cannot be run over an earlier corpus.

1. Keep each round's raw per-role NDJSON — the file the reviewer wrote, before `--merge`.
2. **Relabel one of the two runs' `role` before merging.** Attribution credits the role string, so two runs sharing one label collapse into a single contributor: merging an `implementer` round with a second `implementer` round reports one row whose `unique` is just the count of the two rounds' combined clusters, and the question is unanswerable. Stamping the second file's rows `implementer@<model>` keeps them apart. `role` is free-form attribution metadata — `--merge` requires `severity`, `finding`, `location` and `evidence`, and never checks `role` against the corpus.
3. `tp review --merge <round-a>.ndjson <round-b>.ndjson`, then read the two `overlap_report` rows.

`unique` is what only that model found, `shared` what both found, and `trim_candidate` on the second label is the answer *no* — the second model contributed nothing the first did not. It is a measurement of the two rounds merged, one role, and nothing more.

`--merge` is the read because `tp review --status`/`--report` compute `overlap_report` over the **latest recorded round only** and therefore can never span the two rounds. The relabelled `role` travels into whatever you `--record`, so record a copy with the corpus id restored if round history should keep it. No flag or config supports the recipe — it is the existing instrument read along a second axis.

**Transparency fields (v0.29.0, §9):** prompt emission (`tp review`/`tp audit`) reports `skipped_roles: [{role, reason}]` naming every corpus role it did not emit (`reason` ∈ `no-checklist-items` / `no-spec-change` / `domain-mismatch` / `no-baseline` / `disabled-by-spec`, plus `role-filter` for each emitted role `--role` narrowed away — under a driver (`TP_RUN_ID` set), only a prompt no sibling unit covers, which is none: every corpus role and, when the round carries it, review's `regression` is its own unit; `[]` when none skipped; `tp epic review` adds `no-units` for a graph role asked no unit of its kinds, Epic Graph). Merge/`--status` summary adds `attribution_excludes: ["regression"]` **only** when excluding the built-in `regression` role causes `merged_count` to exceed the overlap-report finding count (omitted otherwise). `tp audit --merge`/`--status` emit their own `overlap_report` over non-PASS rows clustered by `(item_id, category)` with the same `{role, unique, shared, trim_candidate}` shape.


**`--role` payload contract (v0.36.0).** `--role <name>` narrows a `tp review`/`tp audit` emission to
one role; it is what a unit runs as its own first command. It takes exactly one value and is not
repeatable, and `--role ""` is refused as an unknown role rather than read as an absent flag. It is
legal wherever prompts are emitted and refused (exit 2) where none are, checked before the mode's own
argument validation:

| Command | `--role` legal in | `--role` refused in |
|---|---|---|
| `tp review` | default, `--perspective`, `--diff-from`, `--verify` | `--merge`, `--record`, `--status`, `--report`, `--resolve`, `--resolve-all`, `--rewritten` |
| `tp audit` | default only | `--merge`, `--record`, `--status`, `--resolve`, `--resolve-all` |

The exit-0-empty class below is forced, not a courtesy: a corpus role with an empty checklist is
still spawned as a unit and emits no prompt, so its own first command must not fail. What the payload
does is:

| Name class | Exit | `prompts[]` | Other keys |
|---|---|---|---|
| in the emitted set | 0 | exactly one entry, **byte-identical** to that role's entry in the same invocation without the flag | unchanged, except `review_loop.instruction` (below) and the `role-filter` entries `skipped_roles` gains |
| recognised, not emitted this round | 0 | `[]` — an array, never `null` | when the name is one *this* phase skipped, `skipped_roles` carries its own reason. A name recognised only through the **other** phase's corpus appears nowhere in `skipped_roles` — `tp review <spec> --role spec-coverage` exits 0, and the array holds whatever else the round skipped (at round 1, `regression`/`no-baseline`) plus a `role-filter` entry for every role the round emitted. The five single-prompt modes (the four `--perspective` values and `--verify`) carry `skipped_roles` under these same rules — an entry for what `--role` narrowed away, `[]` when nothing was, and the panel's `--compact` rule — but never the driver rule above, since no unit kind runs `--perspective` or `--verify` |
| recognised nowhere | 2 | — | stderr carries `{"error":"unknown role: <name>","code":2,"hint":"this invocation emits: …"}`; the hint is built from the invocation's own emitted set plus `skipped_roles`, not from the corpus, because `regression` is emitted and belongs to no corpus. Nothing is written to the state directory |

Recognition spans the user corpus **and** the embedded default corpus for **both** phases, plus the
built-in `regression`. `tp review` never emits an auditor id, so a set built from one phase's
emission would make an auditor's own first command a usage error.

`review_loop.instruction` is the one key `--role` rewrites, and it has two rules. **An empty
`prompts[]` gets an empty key** — a payload with no prompt can support no directive at all, in every
mode. **A one-prompt payload gets a sentence-subset**, described next. Unrestricted the key is
addressed to a caller holding the whole panel (spawn a sub-agent per prompt, `--merge`, `--record`, `--status --check`,
the regression ordering, the uncounted delta pass); under `--role` it is a **sentence-subset** of
that string containing no directive a single-prompt payload cannot support. Nothing else moves:
`prompts[]`, `review_loop.instruction` and the `role-filter` entries in `skipped_roles` are the only
differences between a `--role` payload and the unrestricted one, `review_loop`'s other members
included.
**`--compact` disposition (§8.4):** decision-critical new fields survive `--compact` — `bookkeeping`, `suggested_files`, `max_rounds`/`rounds_remaining`/`in_flight_round`, `next_action`, `nonblocking_open` (review-only, emitted only on an accepted-open clean round), the audit `by_severity` (v0.37.0, emitted only on a round holding a non-`PASS` row), `spec_truncated` (emitted only when the spec was cut), `epochs` on both `--status` payloads (v1.14.0, emitted only once an epoch exists), and the audit's `notices`, `prompts[].file_count`/`file_pool` and `graded` (v1.15.0); explanatory fields are omitted — `skipped_roles`, `attribution_excludes`, `location_clusters`, the audit `overlap_report`, the report `note`, and the wrapper-drift diagnostics `harness_note`/`harness_stale`. **One exception:** under `--role`, `skipped_roles` survives `--compact` when it is non-empty or `prompts[]` is empty, because a narrowed payload is where the reason stops being explanatory — it says what the payload leaves out. `tp audit --compact` also omits `prompts[].checklist_items` and `prompts[].affected_files`: both duplicate content already rendered into `prompts[].prompt`, and together they are about a fifth of the audit payload (a 3-role/5-file run drops from ~24 KB to ~17 KB). Default output is unchanged — both stay arrays, never `null`.

**Role staleness** (`tp review --status`/`tp audit --status`): each recorded round stores `roles_hash` (`"builtin"` on the defaults, else a clone-stable sha256 over the phase's user files). `--status` reports `roles_stale` beside the spec `stale` flag; a pre-v0.25.0 round with no stored hash is treated as matching.

## Finding `class` and Report

**Required keys and attribution keys (v1.1.0).** Both gates require four keys of a review finding — `severity`, `finding`, `location` (a `§`-anchor) and `evidence` — and neither lets a row through without them: `tp review <spec> --record` refuses the file, naming every offending line in one exit; `tp review --merge` skips the row, warns on stderr and counts it as skipped. `role` and `class` are attribution and cluster keys, and **no gate requires either** — a row carrying neither records at exit 0, with one stderr advisory about the absent `role` and the class-less finding clustered on its own. Until this release this contract read `role`, `location`, `class` and `severity`, which disagreed with the gates in both directions at once: it named two keys neither gate checked, and omitted `finding`, which `--merge` required at `v1.0.1` (`internal/cli/review_merge.go:192`). That was already true before `evidence` joined the set.

**Recording the inbox (v1.20.0).** `tp review <spec> --record-inbox` records the collected round from
its inbox, `.tp-review/<base>/review-inbox/round-<N>-<role>.ndjson`, one file per role the round
owes. The emission stores that list beside the role files (`round-<N>.roles.json`): every prompt it
built before any `--role` filter, `regression` included when the round carried it, so a role a
`--diff-from` round or the spec left out is not owed. Each row is stamped with its file's role, the
rows are written to `round-<N>.merged.ndjson` beside them, and that file is recorded as `--record`
records one, so a refusal there names its lines. It exits 3 when the round was not emitted, was
emitted without the list (before v1.20.0: emit it again), or a role of it has
no file (the message names every such role; a role that found nothing writes an empty file), 1 for a
line the reader skips or a row naming another role than its file's, and 2 beside `--record` or
under `TP_ROUND`.

**A hand file over an emitted round (v1.21.0).** `tp review <spec> --record <file>` exits 3 when the
round it would record was emitted with its `round-<N>.roles.json`, naming `--record-inbox`: a hand
file cannot tell a role that found nothing from one that never ran, and a row deleted from it would
leave the round without a disposition. The same rule holds under `tp run`, where the record unit
merges the role files in `$TP_ROUND_DIR`: it records only when every owed role's
`role-<role>.ndjson` is there, never on the environment variable alone. `--record <file>` still
records a round nobody emitted (a `--no-state` emission writes no snapshot), one emitted before v1.20.0,
and a re-record of a recorded round (`TP_ROUND` naming it). The emission now fails, exit 3, when it
cannot write the list, since a round without one would read as emitted before v1.20.0. Every review
`next_action` and blocker command that records a round names `--record-inbox`, which also reads the role
files a `tp run` collected in its round directory when it stopped before its record unit.

Finding text and `class` slugs are written in **English** whatever language the spec is in — the rows are committed artifacts and `--merge` clusters slugs byte-for-byte, so a second language splits one idea into two families; see "Recording language" in `SKILL.md`. The `class` field is free-form (a kebab-case slug, the dedup/cluster key), and an arbitrary class is carried through `--merge`/`--resolve` untouched. `tp review --merge` clusters by `(location key, class)` — a finding with no class is its own cluster — and emits each cluster's representative (highest severity, then lexicographic role, then finding text) annotated with `found_by`/`found_by_roles`. `tp review --report` adds a `by_class` breakdown, the per-role `overlap_report`, and `mechanize_candidates` (a class in ≥ 2 distinct rounds OR ≥ 5 times in one round), sorted by total descending, ties alphabetical.

**Whitespace, exactly (v1.1.0).** Both gates decide *empty* after `strings.TrimSpace`, so the whitespace this release means is the set `unicode.IsSpace` defines — tab, newline, vertical tab, form feed, carriage return and space, plus U+0085, U+00A0, U+1680, U+2000–U+200A, U+2028, U+2029, U+202F, U+205F and U+3000 — and nothing outside it. Every other character is content, the zero-width ones included: a one-row file whose `evidence` is a single U+00A0 makes `--record` exit 1 naming line 1, and the same file with U+200B instead records at exit 0.

**Canonical class `over-specification` (altitude).** The review output contract documents one canonical `class` value, `over-specification`. Its definition, the severity that decides whether it blocks, and why it is never mechanized are in [SKILL.md](SKILL.md).

## Audit JSON Schema (v0.23.0 — clean break from v0.22.0)

`tp audit` emits one prompt per non-empty role. There is no `--legacy-format` flag; downstream consumers MUST update.

| Field | v0.22.0 | v0.23.0 |
|-------|---------|---------|
| `prompts[].role` | a single fixed `implementation-auditor` | any active role id from the corpus |
| `prompts[].category` | always `null` | REMOVED |
| `prompts[].prompt` | paragraph text | structured; shared arm: Role → Role Rules → Project Context → JSON-array Checklist → Disposition → Affected Files → Output Schema; `spec-coverage`: Role → Role Rules → Spec Excerpt → JSON-array Checklist → Affected Files → Output Schema |
| `prompts[].checklist_items` | absent | `[]ChecklistItem` (`item_id`, `type`, `spec_line`, `section`, `text`, `expected_evidence`) |
| `prompts[].affected_files` | absent | `[]{path, tasks, diff_summary}` |
| `prompts[].file_count`, `prompts[].file_pool` | absent | v1.15.0: listed files, and the pool they were cut from |
| `notices` | absent | v1.15.0: `[]{kind, message, files?}`, omitted when empty |

Item ids are deterministic: `table-<t>-<r>`, `list-<l>-<n>`, `task-<id>`, `file-<role-id>-<slug>.<digest>` (the slug derives from the file path plus the item text, cut to 40 characters, and the digest is the first 16 hex characters of the sha256 of the cleaned path, so an id is a function of the role and the path alone; `--affected-files` paths are cleaned, made repo-relative and deduped first. A prior round's ids of the earlier form, with no digest, name no item of this round, and the prompt lists them apart to be matched by `evidence_file`), `finding-<n>`. Sub-agents return one NDJSON row per checklist item: `{item_id, status(PASS|PARTIAL|FAIL), evidence_file, evidence_lines, category, severity, notes, class?}`. `category`/`severity` are `null` for PASS and one of the enum values for PARTIAL/FAIL. Finding category enum: `security > concurrency > error-handling > correctness > contract` (resolution precedence when several apply — the auditor picks one, tp does not resolve for it). **`tp audit --record` enforces the enum (v0.34.1):** a row carrying anything else aborts the record at exit 1, naming every offending line at once and listing the five, and no round file is written. A row with no `category`, which is every PASS row, is untouched.

**`file_summary` (v0.35.0):** `{total_files, total_lines, chars_included, truncated, total_changed}`. Auto-detect caps the audited set at **50** files. `total_files` stays the **audited** count, `total_changed` is the **pre-cap** count, and `truncated` is true when that cap bit or, from v1.15.0, when a role's cap cut the list a prompt carries (a `*-files-cut` notice below). The stderr notice names both numbers — `63 files changed, auditing first 50 — name the rest with --affected-files` — but the flag lives in the payload, so `--quiet`, which erases that line, cannot hide the truncation from a driver. `--compact` drops `file_summary` in its entirety, and the flag with it; the `notices` array and each prompt's `file_count`/`file_pool` survive it.

**`spec_truncated`:** `{path, kept_bytes, total_bytes}`, present only when the spec a role reads
inline was cut at `engine.SpecContentCap` (10,000 bytes) — at the top level of the `tp audit`
payload (the spec-coverage excerpt) and of the `tp review` payload in every `--spec-inline` mode (the
panel, `--verify`, and the `code-audit`, `documentation` and `testing` perspectives). The cut lands
on a rune boundary, the prompt's marker names the same counts, and the key survives `--compact`.

**File lists, cuts and what a round graded (v1.15.0).**

- **Order.** The code roles share one list: files whose path holds `lock`, `validate`, `auth`,
  `secret` or `perm` first, then the rest, each group by churn — lines added plus deleted over the
  audit's own ranges, descending, ties by path. The churn is read with `-c diff.external=
  --no-ext-diff --numstat -M -z`, so a renamed file ranks by its own edit under its new path; a
  file with no measured diff, a binary's `-` included, comes last in path order. Every path list the
  audit reads from git is NUL-separated (`-z`), so a path git would C-quote under `core.quotePath`
  (non-ASCII, a tab) matches its churn. `CodeFileCap` (10) then cuts the list; spec-coverage keeps
  its own order and `AuditFileCap` (20).
- **A named list is not cut.** When `--affected-files` or `--affected-from-tasks` replaced the
  universe, every code role gets the whole list, and its prompt's heading reads
  `## Affected Files (all <n> named)`. The other headings stay: `(max <cap>)` when nothing was cut,
  `(<n> of <pool>)` when the cap bit.
- **`prompts[].file_count` and `prompts[].file_pool`.** How many files the prompt lists and how
  many its list was cut from; equal when nothing was cut. The pool is counted after the 50-file
  auto-detect cap, which the `auto-detect-cap` notice reports on its own. Both survive `--compact`,
  which drops `affected_files`, so a long named list shows its cost before fan-out.
- **`notices`.** Every cut and universe notice of the round, repeated from stderr as
  `[{kind, message, files?, …}]` and omitted when there are none. It survives `--compact` and
  `--quiet`, and it is taken from the round's prompts before `--role`, so every sibling unit carries
  the same cuts, as `file_summary.truncated` does. The kinds are a closed set:
  - `auto-detect-cap`: auto-detection, or its task-commit fallback, kept the first 50 files;
    `total_changed` is the pre-cap count.
  - `tasks-fallback` (v1.30.0): auto-detection saw no change at all and no `--base` was given
    (an untagged repository after implement committed everything, or HEAD at the latest tag), so
    the files the done tasks' commits touched — the set `--affected-from-tasks` derives — were
    audited instead. The set is cut like auto-detection's, not handed whole like a named list, and
    no file carries a diff annotation, since no comparison measured it. `total_changed` is the
    derived count. A tree where only skipped types changed, an empty `--base` range, or done tasks
    with no usable commit still exit 4 with `suggested_files`.
  - `code-files-cut`: the code roles' list is cut below the auto-detect cap.
  - `spec-coverage-files-cut`: spec-coverage's own list is cut at 20.
  - `named-list-one-prompt` (v1.21.1): a named list longer than the code roles' cap of 10 goes
    whole into each code role's one prompt. Above 10 a role was measured skimming rather than
    reading (121 files in the trial, `spec/1.21.1-measurements.md`); where between the two the depth
    falls is not measured, so it is a notice and nothing is cut.
  - `merge-only-files`: under auto-detection, with a committed range (`--base` or the latest tag), a
    file is in `<rev>...HEAD` but no first-parent, non-merge commit of `<rev>..HEAD` changed it, so
    `git log --first-parent` sees fewer files than the audit. Only the committed range is compared;
    a working-tree edit does not take a file out. `merge_only` is the count, `files` names up to 20,
    and stderr names five.
  - `tasks-differ`: under `--affected-from-tasks`, the task-commit files and the auto-detected
    diff (auditable files, no cap) differ. `untasked` counts the changed files no task touched.
    `outside` counts the task files outside the diff, and is present only when a tag gives the
    diff a committed range — without one the diff is the working tree, which every committed task
    file lies outside. `files` names up to 20 of each side, untasked first.
- **What a round graded.** At emission tp keeps each code role's `file_pool` and the `file_check`
  item ids its prompt listed in `audit-inbox/round-<N>.pools.json`, written atomically and
  identically by every sibling unit. At `--record` the round's entry in `state.json` gains
  `graded: [{role, graded, pool}]`. `graded` counts the distinct listed ids the role returned a row
  for, whatever the verdict, so a file read and found clean counts and an id the round never emitted
  does not; it never exceeds `file_count`. `pool` is the prompt's `file_pool`. The pools file is
  removed with the round's role files; a re-record of the same round (`TP_ROUND`) finds none and
  keeps the `graded` already stored. Only a round whose `hash_scheme` is `snapshot` is graded, so a
  round recorded with no emission carries no `graded`, whatever sits in the inbox. `--record`
  reports the same array, and so does each `audit_rounds[]` entry of `--status`. Both
  `next_action`s open with `latest round graded <role> <n> of <m>, …. ` and end with the step
  unchanged, so the command is still the end of the string. `graded` counts rows returned, not files
  read: in a measured trial a role given 121 files in one prompt graded 121 of 121 while it
  pattern-scanned most of them (`spec/1.21.1-measurements.md`).

## Task Audit (v1.22.0)

A task's code is audited once, soon after it closes, by the code roles `task_audit_roles` lists
(`spec/1.22.0-measurements.md`; the decision note is archived, `spec/backlog/ARCHIVE.md`). The release audit is unchanged; the task audit adds depth
on every closed task's own files, where the release audit's code roles read only the ten files
with the most churn.

**Who owes one.** Every close (`tp done` single, multi and batch, and `tp close`) stamps
the task with `task_audit_owed`, the roles the field listed then; a task closed before the field
was set carries none and owes nothing. The debt is the stamp met with the roles the field lists
now, so a role removed from the field stops being owed. `tp reopen` clears the stamp; the re-close
stamps again, and its new `closed_at` owes a new task audit. Only roles the spec's audit panel holds
are owed; a configured role the panel lacks is listed by `--status` as
`task_audit_roles_outside_panel` and asked by no task audit of that spec.

**Batches.** The owed tasks' auditable files (each commit's changed files under the release
audit's type filter, no tp state, still on disk) are packed in close order, the task id breaking a
tie, into batches of at most ten files; a task over ten files is cut into sorted slices of ten,
each its own batch member. Packing is prefix-stable. A batch is due when it is full (ten files, or
the next task would overflow it), and the last partial batch when every task of the task file is
done. A close owes its files, not its slices: a file a recorded member of the same close read is
settled, so a file deleted or covered later never leaves a slice owed that no batch can fill. A close
with no auditable file left in the tree owes nothing; `--status` counts such closes as
`task_audits_nothing_to_read`. Before packing, a file every owed role already has a row on,
from a task audit that read it at a commit the file has not changed since, drops from its task, and
ten is counted after the drop; a changed file is read again.

**Emission and record.**

| Command | What it does |
|---------|--------------|
| `tp audit <spec> --task-audit [--role r]` | Emits the task audit due now, or re-emits the one in flight. The payload is `{spec, task_audit, owed, prompts}`: `task_audit` is `{seq, tasks, files, roles, head, regrade}` or null when none is due, and `owed` says whether a closed task still owes one. The batch is frozen before any prompt, in `.tp-review/<base>/task-audit-inbox/batch-<seq>.json`; each role writes `task-audit-inbox/round-<seq>-<role>.ndjson` (`$TP_ROUND_DIR/role-<role>.ndjson.part` in a run). The prompt is the release audit's file check over the batch's files as a named list, with one added line: follow every call out of these files one hop into its callee to learn its error and exit contract; a row anchors in the batch's own files. Its Prior Round section lists every open carried row on the batch's files, with its reason and lines, so a PASS that clears a row was shown it; an audit round's Prior Round lists open task-audit rows the same way. |
| `tp audit <spec> --task-audit --record-inbox` | Records the task audit in flight as `task-audit-<seq>.ndjson` and appends its entry to `state.json`'s `task_audits`. Exit 1 when a role's file is missing, when a row grades an item its prompt did not ask, or when an asked item has no row (a file counts as read only when every role graded it); exit 3 when no task audit is emitted. |

One audit emission of either kind is in flight per spec: `--task-audit` exits 1 while a release
audit round is emitted and unrecorded, and `tp audit <spec>` exits 1 while a task audit is.
`--task-audit` with another mode flag and a `--role` the batch does not ask each exit 2
(`--record-inbox` without `--task-audit` records the release round, v1.32.0); a role file that does not parse exits 1 at `--record-inbox`, and a
frozen emission that cannot be read exits 3.

**The `task_audits` entry**: `seq`, `members` (`{id, closed_at, piece, pieces, roles, files}`, none
on a re-grade), `files`, `roles`, `head` (the commit it read), `regrade`, `fix_pass`, `emitted_at`,
`after_audit_round` (how many audit rounds were recorded before it), `recorded_at`, `file`,
`findings` and `clean`. A task audit counts toward neither `audit_max_rounds` nor the clean rounds.

**Carried set.** Task-audit rows carry under the release audit's `(role, item_id)` keys, with the
same item ids, so a PASS in either kind clears a row of the other. The order is one sequence: a
task audit recorded after audit round k sits after it and before round k+1, task audits after the
same round by `seq`. An epoch (`tp review --rewritten`) records `after_task_audit` and cuts every
task audit at or below it; task audits read code, not the spec, so they never make an epoch due.

**Presence.** The audit is not converged, nor done at its cap, and `--status --check` exits 1, while a closed task owes
a task audit. `--status` then carries `task_audits_owed` (the task ids) and `next_action` names
`tp audit <spec> --task-audit`; `task_audits` is the count recorded. A task file that cannot be
read holds the audit too, shown as `task_audits_unknown` with its path. Presence, the emission and
`tp run`'s oracle compute the debt with one function, so a debt always has a unit or a blocker.

**Re-grade.** Once every task is done, a file a task audit graded is asked again for a role whose
row on it is open in the carried set when that row's latest grading claims a fix
(`--resolve … fixed`), or when a task audit graded it at a commit the file has changed since. A
re-grade is a `task_audit` with `regrade: true` and no members; one a fix claim made due is a
`fix_pass`. A row a fix pass graded after the latest audit round is not asked again before the
next round, so a fix and a re-grade cannot cycle past the round cap.

## Found Tasks (v1.31.0)

A unit that runs into a defect outside its own task files a **request** (`tp found add`, one defect
per request); it never sweeps code for defects, and the implement and audit-role unit prompts say
so. `tp found apply` turns well-formed requests into **found tasks** and places them; a request that
needs a choice goes to a **decision unit**; what neither settles waits in the spec's **queue** for
the person. The command contracts are in [Found requests and the queue](#found-requests-and-the-queue-v1310) above.

**The request store** is part of the cycle's run state, `.tp/run-<key>%found.json` beside
`run-<key>.json`: git-ignored, kept across a run's restart, never the task file. A request carries
`location` (`file:line`), `reproduction`, and either the Fix fields `expected` and `observed` or a
`question` with `alternatives`; `blocks`, its finder (a task, or an audit round and `role:item_id`),
and an arrival `seq` (ids `F1`, `F2`, ...). Filing changes no task.

**Applying.** `tp run` applies after every unit; an audit unit's requests only once its round is
recorded. In a hand-coordinated session the pool's `Stop` hook (`tp pool --stop-hook`) refuses the
coordinator's stop once while a task file it coordinates holds an unapplied request, naming
`tp found apply --file <task file>`. One apply, under the task-file lock:

1. **Dedup.** The key is the location's file (a trailing `:N` stripped) plus the reproduction with
   whitespace runs collapsed. A request matching one in its batch, or one whose outcome is open, is a
   duplicate: it opens nothing, and its finder is placed against the kept outcome.
2. **Attach.** A request whose file is in an open task's `touches` (not its finder's) opens nothing,
   does not count against `found_max`, and lands in that task's `found_notes`, shown by `tp show` and
   `tp brief`.
3. **Open.** A Fix-shaped request (all four Fix fields, no question) becomes an open task `found-<request>` (`found-f1`),
   blocking requests first, then by arrival, while the task file holds fewer than `found_max` found
   tasks. Past the cap it becomes an open queue entry carrying the defect.
4. **Undecided.** A request with a question waits for the decision unit.

**The found task** carries `origin` — `finder_task`, or `audit_round` and `audit_row`, plus the
request's `location` — in place of `source_sections`, never both; `origin` satisfies the entry check.
Its brief carries `task.request` `{location, reproduction, expected, observed, first_step}` and no
`spec_excerpt`. Spec coverage leaves tasks with `origin` out of its denominator; a task audit reaches
them through their files, and a found task's commit does not reset the audit's clean-round streak.
When the reproduction does not fail for the stated reason, the unit runs `tp found handback`:
`handed_back` (managed; cleared by `tp reopen`) marks the close, and an open queue entry holds the
request. `tp add` refuses (exit 1) a `source_sections` entry that names no heading of the spec.

**Placement** adds at most one edge. A non-blocking found task depends on its task finder (an audit
row's on nothing); a non-blocking duplicate or attachment adds no edge. A blocking request makes the
finder depend on the outcome, returns a `wip` finder to `open` and spends none of its retries. A
blocking request whose edge would close a cycle, or that has no task outcome, becomes an open queue
entry, and its finder **waits**: open, out of the ready set, until the entry is settled. When only
waiting tasks remain the decision unit runs first if a request is undecided, and the run stops with
`no-ready-task` if none is ready after it.

**The decision unit** (unit kind `decision`, agent `tp-decider`, never the finder) takes 1 to 5
undecided requests in arrival order and answers each once with `tp found answer`: `task` (the Fix
fields, a reproduction it ran and saw fail, and a quote tp finds verbatim, whitespace-normalised, in
the cited spec, `CLAUDE.md`, `CONVENTIONS.md` or `REFERENCE.md`; applied like a Fix-shaped request,
counted against the cap, never a duplicate of the request it answers), `conforms` (the expected
behaviour already holds, with a quote checked the same way; no task, a decided queue entry) or
`human` (everything else; an open queue entry with the question and alternatives). When in doubt it
answers `human`, and a rule-9 decision is never its to make.

**The queue** is `<base>.queue.json` beside `<base>.tasks.json`, committed: `{entries: [...]}`, each
entry `{id, state, request, location, question, alternatives, reproduction, expected, observed,
finders, answer, cited, quote, task, reason}` (empty fields omitted), ids `Q1`, `Q2`, .... `state` is
`open` (awaiting the person), `decided` (a `conforms` answer, kept so it stays auditable), `settled`
(made into `task`) or `rejected` (with `reason`). `tp found settle` is the person's step: a task it
makes carries `origin.queue_entry`, does not count against `found_max`, and the entry's finders now
depend on it; a rejection makes them ready. An open entry holds only its finders: with none, `tp
review/audit --status --check` and `tp resume`'s phase read as if it were not there. `tp resume`
reports `found_queue {open, holds}`, and a converged review or audit payload carries `found_open`,
the open entry count, present at zero. It replaces the deferred `tp note` inbox.

**The cap.** `found_max` (default 5, 0-100; see Workflow Fields) counts the tasks with `origin` the
task file holds, done ones and `task` answers included, tasks the person settled excluded; it is read
from the task file, not a run, so a stop and a restart do not lift it. **0 is uncapped**, as `review_max_rounds` reads it; not every `*_max`
field does. Raising it, or setting 0 over a cap, is an operator decision: under `TP_UNATTENDED` it
exits 2 and escalates under `raise-found-cap`.

**The audit's part.** A row on an item the round asked keeps the audit-fix path. A Fix-shaped
finding outside the spec's surface is filed with `tp found add --audit-row <role:item_id>` by the
audit-role unit; recording the round writes that row's disposition, `{status: wontfix, evidence,
request: "F<n>"}`, so no unit accepts a finding, and the request is applied after the record.

**The fence holds under `tp run` only.** With both `TP_UNATTENDED` and a non-empty `TP_UNIT_KIND`
set, a unit of any kind but `decompose` that calls `tp add`, `tp import` or `tp set depends_on`, and a
unit of any kind that calls `tp found settle`, exits 2 naming `tp found add`. Outside a run — a
person, or a hand-coordinated session — every one of these commands works as before.

## Grounding (`tp ground`, v1.0.0)

`tp ground` checks a spec's claims against the world before review is told they hold. The loop and
its place in Workflow A are in [SKILL.md](SKILL.md); this section is the record's schema, the enums
`--record` validates against, and what each mode returns.

### What each mode returns

| mode | stdout | shape |
|------|--------|-------|
| `tp ground <spec>` | JSON | `{spec, round, snapshot, floor, output_path, floor_size, carried, prompt}` — one `prompt` **string**, not review's `prompts[]` array. Grounding asks one question of every unit, so there is no panel, no role and no `--role`. `floor_size` is the **floor, not the ask**: the ask is the difference, `floor_size - carried`, and the prompt states it in words. `output_path` is `<spec dir>/.tp-review/<base>/ground-inbox/round-<N>.ndjson` (v1.12.0): in the spec's own state directory, so same-base specs in different directories never share it, and apart from the recorded `ground-round-<N>.ndjson`. `--record` removes it once the round is on disk, and exits 3 when pointed at the pre-1.12.0 name `ground-<base>-r<N>.ndjson` in the working directory, naming the path to move it to; that name is never read, since a file there may be another spec's. The plugin's `PreToolUse` fence lets exactly this name through, as it does the epic review inbox |
| `--units` | **plain text** | one line per floor unit, `<unit_id>\t<text_sha>\t<text>`, in emission order. It writes nothing and emits no round, and it derives from the spec as it stands rather than from a snapshot — which is why every line carries its own hash: a spec edited since the emission disagrees with the index visibly |
| `--record <file>` | JSON | `{spec, round, floor, file, rows, carried}` — `rows` counts the payload's rows, `carried` the dispositions the carry brought forward |
| `--status` | JSON | `{spec, round, emitted, dispositioned, reader_added, off_floor, cut, by_verdict}` for the latest **emitted** round. `emitted` is the same quantity `tp review`'s `ungrounded.floor_size` reports — one number, two names, and the `ungrounded` section below says where they meet |
| `--status --check` | the same JSON | exit 0 when `dispositioned == emitted`, the floor is not one the arms emptied, and `by_verdict` counts no `FAIL`; 1 otherwise. Every condition reads a key the payload prints, so the exit code is reconstructible from it |

A round exists from its **emission**, not from its record, so `--status` reports a round nobody has
come back to as wholly undispositioned rather than reporting the previous round's completeness. N is
the highest existing `ground-round-<N>` plus one and a gap is preserved (rounds 1 and 3 present
yields 4, never 2), so re-emitting before recording reuses that round's number: idempotent while
the spec is unchanged, exit 3 when it changed, unless `--force` discards the emission.

**`carried` is the only machine-readable sign of a carry that FAILED.** A preceding round tp cannot
read back does not refuse the emission: it emits at exit 0 with an envelope of the same shape, asking
for every unit, and the line saying so is an `output.Notice` on stderr — which `--quiet` removes.
`carried: 0` beside a floor that did not move is the fact that survives. `--record`'s envelope
carries the same pair as two counts rather than one sum: `rows` is what the operator handed in and
can check against their own file, `carried` is what tp added, and folding them reports a number that
matches neither artifact.

**Three kinds of line reach stderr, and a driver must expect all of them.** `output.Notice` writes
plain text and `--quiet` suppresses it; `output.Error` writes the failure envelope, `{error, code,
hint?}` under `--json`; and `tp review --merge … -o -` / `tp audit --merge … -o -` write their
summary there, a pretty-printed JSON object over several lines (v1.7.0), ahead of any envelope.
`output.Error` is terminal — checked over the whole tree at `93d89673`, every non-test call site is
within a few lines of an `os.Exit`, with no exceptions — so when an envelope appears it is stderr's
**last** line. Parse the last line for `code`; read anything above it as notices or that summary.

`by_verdict` carries all six verdicts, zeros included, and counts **every row the round recorded** —
so it is larger than `dispositioned` alone, which counts only floor units. **The two sides count
different things and are not an identity: `by_verdict` counts ROWS, `dispositioned` counts UNITS.**
Nothing stops two rows from naming the same floor unit, and then the totals separate. Measured
against a control: a round of two rows naming two floor units records `dispositioned 2` and a
`by_verdict` total of 2; the same round with a third row naming the first unit again records at exit
0 with `dispositioned 2` and a `by_verdict` total of **3**, `reader_added` and `off_floor` both 0.
So read the sum as
`dispositioned` plus `reader_added` plus `off_floor` **plus any repeat rows**, or do not sum it at
all — each verdict's own count is what it is for.
`reader_added` counts rows whose `unit_id` is `null`; `off_floor` counts rows naming a unit the index
emitted as `(cut)`. Neither moves either side of the ratio, and they are two counts rather than one
because they are evidence about different halves of the derivation: *the arms never produced this
unit* against *the arms produced it and then cut it*.

**`cut` is the key `--check`'s empty-floor condition reads, and it is why exit 1 is not always undercoverage.**
It counts the units §2.1 produced that the arms dropped, and it is no part of the ratio — a cut unit
owes no disposition. A floor of no units makes `dispositioned < emitted` read `0 < 0`, which is
false, so coverage alone certifies a document nobody checked. `cut` is what tells the two zeros
apart: `emitted: 0, cut: 0` is a document §2.1 produced nothing from and exits **0**;
`emitted: 0, cut: N` is a document whose every sentence the arms dropped and exits **1**. A stderr
notice names the floor file where those units are listed, but the notice is an `output.Notice` and
`--quiet` removes it — the key is what survives, on the same reading as `carried` above and audit's
`file_summary.truncated`. `cut` is present at zero rather than omitted, so a driver never has to
decide what an absence stands for.

`tp review`'s `ungrounded` advisory is **absent** on that state and does not contradict it: no unit is
undispositioned, so there is nothing for the advisory's own rule to report. The two answer different
questions — *which units has this round not come back to* against *did this round check anything* —
and `--status --check` is where the second one is answered.

### The recorded row

`ground-round-N.ndjson` holds one JSON object per line — the payload's own bytes, never a
re-serialisation, so a key the table below does not name survives the record instead of being
dropped. Blank lines are skipped; every other line is a row. **An unknown top-level key is rejected**
(`field "carried_form": is not a field a ground row takes`), and `null` fails every cell but
`unit_id` and `note`.

| field | type | required | meaning |
|-------|------|----------|---------|
| `unit_id` | string \| null | the **key** always | `u<N>` copied from the index row. `null` for a claim the reader added; a missing key is an error, because absence and `null` must differ here and nowhere else |
| `anchor` | string | yes | the `§n(.n)*` heading the unit sits under, `§0` before the first one |
| `text_sha` | string | yes | the index's hash for that unit — the first 12 lowercase hex characters of the sha256 of the canonical unit text, UTF-8 encoded. A reader-added row supplies its own |
| `ordinal` | integer | yes | the 1-based index of this unit among those sharing its `text_sha`, in emission order; `1` when the hash is unique. The carry joins on `(text_sha, ordinal)`, so neither half is optional |
| `verdict` | enum | yes | one of the six below |
| `kind` | enum | unless `NOT-A-CLAIM` | one of the seven below. Optional on `NOT-A-CLAIM`, where a unit may state a decision *and* a checked fact — and optional per cell, so `kind` may be carried there without `tier` |
| `tier` | enum | unless `NOT-A-CLAIM` | one of the six below — **the deepest tier actually reached**, never the tier the kind requires |
| `evidence` | string | iff `tier` is present | free text: the command that was run, or the artifact and line that was read. Deliberately unstructured, because `tier` is the structured field and `evidence` is what a later reader re-runs |
| `partial_kind` | enum | iff verdict is `PARTIAL` | `two-readings`, `reason-not-conclusion`, `true-when-written` |
| `held_at` | string | iff `partial_kind` is `true-when-written` | the commit, tag or date at which the claim held |
| `causes` | array | iff verdict is `QUESTION` | three to five `{cause, prediction}` objects, ranked. Both halves are required in **every** entry, and a count of 2 or of 6 is rejected |
| `carried_from` | integer | no | the round the disposition was **first** decided in, which is not in general the preceding round. Written by the carry when it is absent — but **descriptive**, not owned: a row that supplies its own value keeps it, and the carry does not overwrite it. The type and a 1-based floor are enforced; the value's relation to its round is not (§7.2) |
| `note` | string | no | free text |

**Validation is atomic.** The whole payload is parsed before anything is opened, created or
truncated, so one bad row writes no round file and leaves the state directory exactly as the emission
made it. The message names the field and the **file's** line number — blank lines counted, so the
number indexes the file an operator opens.

### Verdicts

| verdict | means | and demands |
|---------|-------|-------------|
| `PASS` | evidence at a tier acceptable for the kind supports the claim | nothing |
| `PARTIAL` | true under one reading and not another, or the conclusion holds while the stated reason does not, or it was true when written | `partial_kind` says which |
| `FAIL` | evidence at an acceptable tier contradicts it | repair the claim |
| `UNVERIFIABLE` | no acceptable tier is reachable at all | `tier` records the deepest one attempted |
| `QUESTION` | the attempt did not settle it — either the result was unclear at an acceptable tier, or the tier reached is not one the kind accepts | `causes` |
| `NOT-A-CLAIM` | the unit is a decision, a prediction, or prose carrying no assertion about the world | nothing |

`NOT-A-CLAIM` is a verdict rather than an omission: coverage obliges a disposition for every floor
unit, so without a recordable value for a non-claim every spec would be permanently uncovered.
`UNVERIFIABLE` counts as dispositioned — it is a settled answer, not a gap.

### Kinds and tiers

**The tiers are not ordered.** A tier is acceptable for a kind or it is not; the sets are the whole
rule. Past `run`, a "deeper" tier is not more of the same evidence but evidence about a *different
subject* — `probe`, `red-green` and `break-and-control` rank rigour on an artifact the unit built,
while `read`, `query` and `run` examine the real one.

| `kind` | the claim is about | acceptable `tier`s |
|--------|--------------------|--------------------|
| `document` | what a document says | `read` |
| `code-structure` | how code is structured | `read`, `query` |
| `corpus` | what the corpus contains | `query` |
| `behaviour` | existing behaviour | `run`, `red-green` |
| `mechanism` | whether a proposed mechanism works | `probe` |
| `defect` | whether a defect is real | `red-green` |
| `guard` | whether a guard measures anything | `break-and-control` |

| `tier` | what was done |
|--------|---------------|
| `read` | read the artifact |
| `query` | ran a read-only command over the corpus (a search, a query, a listing) |
| `run` | ran the shipped command |
| `probe` | built a probe and ran it |
| `red-green` | wrote the test, watched it red, fixed, watched it green |
| `break-and-control` | broke the subject, ran the suite, **then** ran the control |

Acceptability is enforced **per verdict**, at record:

| the row says | and the rule reads |
|--------------|--------------------|
| `PASS`, `PARTIAL` or `FAIL` | `tier` **must** be acceptable for `kind`, or the row is rejected naming `tier` and listing the kind's accepted tiers (`"read" says nothing about a "behaviour" claim, and a PASS row must be reached at a tier that does: run, red-green`) |
| `QUESTION` | **no constraint** — either relation is legal, and which one holds *is* the question's shape: an acceptable tier means the unit got there and the result did not settle it, an unacceptable one means it did not get there |
| `UNVERIFIABLE` | no constraint — `tier` names the deepest tier attempted, and the point is that none is reachable |

A row carrying no `kind` on a claim verdict is rejected naming `kind`, before the tier rule runs.

### Exit codes

| code | outcome |
|------|---------|
| 0 | the invocation completed |
| 1 | a row failed validation, **or** the round would record no row at all — the payload's rows plus the carried rows both zero. An empty payload whose every unit carries is not this case and exits 0 |
| 2 | usage: `--check` without `--status`, two of `--units`/`--status`/`--record` together, `--record` with no path argument, `--force` on a mode other than the emission, or a discarding `--force` under `TP_UNATTENDED` |
| 3 | file or corrupt state: an emission over an unrecorded round whose spec changed (without `--force`), a `--record` path that does not exist, a `--record` path that is the pre-1.12.0 scratch name `ground-<base>-r<N>.ndjson` in the working directory (never read; the hint names `.tp-review/<base>/ground-inbox/round-<N>.ndjson` to move it to), and for `tp review` and `tp audit` too: a tree mode whose task file (or spec) belongs to another project (the cross-tree refusal, naming the directory to run from), a `.tp/config.json` of that project that cannot be read or parsed, and `--merge` of an input named in the pre-1.12.0 role-file shape `<phase>-<base>-r<N>-<role>.ndjson` whose `<role>` is a role tp knows (the hint names the inbox file to move it to; any other name in that shape merges as before), no prior emission for the round, an unreadable preceding round, or a state directory holding an unparseable `state.json`. An unreadable preceding round is a **notice at emit** (exit 0) and a refusal at `--record` — the round is decided at the record |
| 4 | the write lock could not be taken within `lock_timeout_seconds` |

The lock's target is the **spec path**, not the state file: `.tp/locks/<spec-file>-<hash>.lock`,
where every other tp lock lives — and that `.tp/` is the **project's**, found by walking up from the
spec, not a `.tp/` beside it. Running `tp ground spec/1.0.0.md --record` in a checkout of this
repository put the lock at `.tp/locks/1.0.0.md-<hash>.lock` and created no `spec/.tp` at all. Only
when the walk finds neither a `.tp/` nor a git root does it fall back to the spec's own directory,
`<spec-dir>/.tp/locks/…` — the shape a bare fixture sees, and the one to expect in a temp dir.
`--record` reads the round number from the state directory and
writes the round file into it, so both are inside one lock and two concurrent records cannot compute
the same N.

### Files, and what a ground round must not disturb

| File | Written by | Content |
|------|------------|---------|
| `snapshot-ground-round-<N>.md` | emission | the spec's bytes as that round read them |
| `floor-ground-round-<N>.txt` | emission | the index derived from those bytes: one row per unit, `<unit_id> <anchor> <text_sha> #<ordinal> <bytes>B`, or `<unit_id> <anchor> (cut)` for a unit the arms dropped |
| `ground-round-<N>.ndjson` | `--record` | the round's rows, payload bytes plus the carried ones |

`--record` reads the **frozen floor**, never the spec, so a spec edited between emit and record does
not re-floor the round. The `(carried)` marking a round-2 prompt shows lives in the prompt alone —
the floor on disk is the unmarked index the round is graded against.

A ground round writes **nothing** into `state.json`: it creates none, and leaves an existing one
byte-identical. Grounding is discovered by filename through its own prefix list, so a directory
holding only a ground round and its snapshot loads cleanly rather than reading as review state with a
missing index. A ground round also runs on a spec with no state directory and creates it — which is
the ordering this release advocates, grounding before review.

### `ungrounded` — the advisory in `tp review`

`tp review`'s top-level envelope carries `ungrounded`: `{round, undispositioned, floor_size}` for the
latest **emitted** ground round. The key is **absent** when every floor unit is dispositioned and
when no ground round exists, on `divergence`'s precedent that a permanently zero-valued key is one
every reader learns to skip. It is emitted once in the envelope rather than per role, it survives
`--compact`, and **review's exit code is identical with and without it** — the advisory tells, it
does not stop.

`floor_size` and `tp ground --status`'s `emitted` are the **same quantity under two names**, so a
driver reading both must not treat them as two facts: `internal/engine/groundadvisory.go` builds the
advisory as `FloorSize: cov.Emitted` from the very `GroundCoverageOf` result `--status` reports. Run
on a checkout of this repository with two of `spec/1.0.0.md`'s floor units dispositioned, `--status`'s
`emitted` and the same tree's `ungrounded.floor_size` were the same number, and `undispositioned` was
that number less 2. **The number itself is deliberately not written here** — the floor moves with
every edit to the spec, and it moved by one while this paragraph was being checked. The identity is
the assignment above, not the value.

### `floor_size` — one name, two quantities

Three of tp's payloads carry a key spelled `floor_size`, and a search for `json:"floor_size"` under
`internal/` returns exactly those three: `tp lint`'s (`internal/cli/lint.go`), `tp ground <spec>`'s
emission envelope (`internal/cli/ground.go`), and `tp review`'s `ungrounded`
(`internal/engine/groundadvisory.go`). All three count the same kind of thing — **uncut floor
units** — so what separates them is not the arithmetic but the *text* it was counted over.

- **`tp lint <spec>`** counts the spec **as it stands on disk**. Lint has no round and reads no
  snapshot; its `floor_size` is the line count of `tp ground <spec> --units` on the same file —
  **while that file carries no frontmatter**. Lint counts `parseSpecFile`'s frontmatter-blanked
  text and `--units` counts the raw bytes, so a frontmatter block can become a floor unit of its
  own, depending on its content.
- **`tp review <spec>`'s `ungrounded.floor_size`** counts the **latest emitted round's frozen
  index**, whatever the spec says now — the same number `--status` prints as `emitted`, by the
  identity above.
- **`tp ground <spec>`'s own `floor_size`** is where the two coincide by construction: the emission
  counts the live text and freezes that very index, so at the moment it prints it is both.

`cut` splits the same way: lint's is over the live text, `--status`'s over the frozen index.

**The two agree while the spec's text has not changed since the latest emission — a condition that is
sufficient, not necessary.** Measured on `spec/1.0.1.md` at `492a0691`, whose latest emission was
round 3: `tp lint spec/1.0.1.md` reported `floor_size: 96, cut: 43` while
`tp ground spec/1.0.1.md --status` reported `emitted: 54, cut: 28` — the spec had been edited many
times since round 3 froze its index. Emitting round 4 from that same unedited text, in an `rsync` copy
of the tree, moved `--status` to `emitted: 96, cut: 43` and closed the gap.

Equal numbers are **not** evidence that the text is unchanged. On a throwaway spec whose round 1 froze
three units, deleting a section added after the emission and rewording a sentence inside a surviving
unit left `tp lint` at `floor_size: 3`, `--status` at `emitted: 3` and `ungrounded.floor_size` at `3`,
while that unit's live `text_sha` read `1638df7a4a1f` against the frozen index's `982cda2bc138`. The
per-unit hashes `--units` prints are what distinguish a matching count from matching text; the counts
alone cannot.

### `review_panel` — the round-1 panel without emitting a round

`tp lint <spec>` also reports **`review_panel`**: the reviewer role ids a round-1
`tp review <spec>` emission of the same spec would carry, with no `--diff-from`. It is a **list, not
a count**, because a count cannot say *which* role is missing.

It comes from the same resolver the emission uses — `engine.ResolveRolePanel`, the pure half of the
split described above — so lint derives nothing a second time. What lint does not take is the
wrapper: the refusals and the notice loop stay with `tp review`, which is why the two commands
disagree on exactly one input.

| the spec's frontmatter | `tp lint` | `tp review` |
|---|---|---|
| nothing, or a partial `tp.review_roles` override | the surviving role ids | the same ids, as prompts |
| **every** reviewer `enabled: false` | `review_panel: []`, exit **0** | exit **2**, no prompts |

Measured on a scratch corpus holding this repository's four reviewers: deactivating `architect`
alone leaves lint reporting `["ax-economist", "implementer", "tester"]`; deactivating all four leaves
it reporting `[]` at exit 0 while `tp review` on the same tree exits 2. **Lint describes a spec; it
does not refuse one** — the empty list is the answer, not an error.

The list is always a JSON array, never `null`: an empty panel serialises as `[]`.

## Loop Integrity (v0.29.0)

Cross-cutting correctness, transparency, and contract fixes — no new lifecycle phase.

### Entry validation (§6)

`tp add` applies the same rules `tp import` applies, at entry:

| Rule | Exit |
|------|------|
| `id` missing/blank/whitespace, or already present | 1 |
| `title` missing/blank | 1 |
| `acceptance` missing/blank | 1 |
| Neither `source_sections` nor `source_lines` | 1 |
| `depends_on` referencing an unknown task | 1 |
| Task JSON is not valid JSON (decoder detail in `hint`) | 2 |

In `--bulk`/`--stdin`, validation runs after the whole batch is staged, so an entry may `depends_on` a task appearing later in the batch.

**Slice normalization (§6.2/6.3):** every task tp writes carries `[]` (not `null`) for `depends_on`, `source_sections`, and `tags`, whichever command wrote it. `tp lint`'s `structured_elements.tables`/`numbered_lists` and `tp stats`'s `tags` are likewise `[]` when empty.

### Coverage on every write (§7)

`AutoFillCoverage` runs after any command that changes the task set or a task's anchors — `add`, `import`, `remove`, and `set` of `source_sections`/`source_lines` — whenever the spec is readable, so `tp init` + `tp add` + `tp validate` is clean with no `import` round trip. Status-only writes (`claim`/`close`/`done`/`reopen`) skip the recompute. When the spec cannot be read, the coverage block is left untouched and `tp validate`'s coverage finding hints the unreadable spec path.

### `spec_excerpt` from `source_sections` (§8)

When a task has `source_sections` and no `source_lines`, `spec_excerpt` is the content of those sections: each entry's heading line plus the body up to the next heading of the same or shallower level, in the listed order, blank-line-joined, capped at 2000 chars. Applies to `tp plan`, `tp show`, `tp next`, and `tp next --peek` (which previously returned `""`). `--compact` still omits `spec_excerpt` entirely.

### Locking (§5.3, §5.4, §12)

- The task-file lock lives at `.tp/locks/<base>-<hash>.lock` (covered by `.tp/.gitignore`), not the sibling `<base>.tasks.json.lock`; a stale sibling lock is removed on first write. tp never stages a path under `.tp/locks/`, and `tp commit`/`--auto-commit` refuse any `--files` path ending in `.tasks.json.lock`. When they drop an accidentally-staged lock they untrack **only** `.tp/locks/**` and `*.tasks.json.lock` — a bare `*.lock` pathspec matches across directories, and until v0.33.0 it recorded `yarn.lock`, `Gemfile.lock` and every other lock file in the repo as deleted.
- **The lock file persists after the lock is released, by design — do not delete it while tp may be running.** flock is held on an inode, so unlinking the file lets the next waiter open the same path, get a fresh inode, lock that, and enter the critical section concurrently; that cost 4 silently lost rounds per 100 four-way concurrent `tp audit --record` runs before v0.33.0. The file is a zero-byte, git-ignored marker; one per locked target, never more.
- `tp init` creates `.tp/.gitignore` (it covers `local.json`, `locks/`, `tp run`'s artifacts: `run-*.json`, `runs/`, `rounds/`, `last_failure-*.json`, and since v1.7.0 the epic review inboxes, `epic-review/*/inbox/`), and since v0.33.0 so does any locked write, so a project that never ran `tp init` does not accumulate an untracked `.tp/locks/`. Entries you add yourself are preserved: the file is only written when one of the required lines is missing.
- Write-lock acquisition retries with backoff until `lock_timeout_seconds` (default 5, range 1-60) elapses, so two concurrent writes both succeed. On timeout tp exits **4** (state) with a hint naming the lock path and the elapsed wait.

### Exit-code conformance (§13)

Exit scheme: 0 success, 1 validation, 2 usage, 3 file, 4 state. `tp add '{not valid json'` exits 2 (decoder detail in `hint`); any cobra flag-parse failure exits 2 as a tp error object; `tp done <id> "<reason starting with a dash>"` exits 2 with a hint naming the `--` separator. Every non-zero error object carries a `hint` naming the next command to run.

**An arity violation exits 2 (v0.35.0).** Every command's `Args` validator is a usage error, so
exit **2** uniformly means "tp did not run the request" and exit **1** stays "it ran and failed" —
the distinction a driver branches on. It used to exit 1 while an unknown command exited 2. Exit 2 is
deliberately not subdivided further: a refusal and a typo are the same instruction to the driver,
which is to stop and hand the unit's log to a human; what separates an *escalation* from either is
the record, and a unit that refuses to write one is a unit failure, which is the same stop.
`tp show`'s arity hint names the **missing argument** (`usage: tp show <id>`) rather than claiming to
name the failing object.

A path that names a **missing file** exits **3** everywhere it can (v0.32.0). A missing `--findings`
path now exits 3 in both phases: `tp review` previously exited 2, and `tp audit` previously accepted
it, verified zero review findings, and recorded the round as clean — a path typo could declare
convergence. A missing spec path exits 3 with a hint naming the spec rather than the task file. Once
a stat of that same path has already succeeded, a later failure passes the OS error as the hint,
because the path was right and the I/O was not.

A line past the **1MB per-line NDJSON cap** exits **3** with a hint naming the cap, at every reader
in the review/audit family (`--merge`, `--report`, `--resolve`, `--verify`, `--record`, and
`tp audit --findings`). It used to warn and drop the rows after the over-long line, which could turn
an unclean round clean. `tp add --bulk`/`tp set --bulk` keep their own warn-and-continue contract.

Both `--merge` modes report **`inputs`** — one `{path, parsed, skipped}` entry per input file, in
argument order — and exit **1** when an input had at least one content line and parsed none of them
(v0.35.0). That is the shape a dropped role takes: a reviewer emitting every line with a trailing
comma used to be skipped line by line on stderr, merge clean, and let `--record` freeze an
undercounted round. Blank and whitespace-only lines, and a line holding only `[]`, are
neither parsed nor skipped and never trigger it. A **zero-byte file
stays the way a role reports nothing found** and keeps exiting 0 — so a clean round is unaffected.
Both exit-1 paths still emit
the full payload — the surviving roles merge, only the exit code changes, and the accounting an
unattended driver reads reaches stdout either way — and both decline the `-o` write: a refused merge
creates no file at the `-o` path and leaves a file already there byte-identical, so it cannot be
walked into `--record` as a round.

**`-o -` (v1.7.0)** writes the merged NDJSON to stdout and the summary — the payload `-o <file>`
prints on stdout, `output_path: "stdout"` — to stderr as JSON, whatever the terminal, so stdout holds
rows alone. A merge that exits non-zero writes nothing to stdout and its summary, without
`output_path`, still reaches stderr ahead of the failure envelope. It is for reading: an empty stream
is how a converged round reports itself, so a refused merge piped into `--record` would record a
clean round; `-o <file>` stays the only way to feed `--record`.

`tp review --perspective code-audit --findings <file>` exits **2**: that perspective never reads the
file, and previously accepted the flag while reporting `previous_findings: 0` about it. A
spec-looking (`.md`) positional handed to `--merge` or `--resolve` exits **2** as well: those modes
take NDJSON inputs only.

### Report accuracy (§14)

`actual_minutes` rounds to one decimal place. When it rounds to `0.0`, `accuracy` is `null` and the task carries `note: "duration below resolution"` (omitted under `--compact`). The summary excludes null-accuracy tasks from `estimation_accuracy` and reports the count via `excluded_from_accuracy`.

### Lint: `empty-section` (§15)

`empty-section` no longer fires on a **container** heading — one whose next heading is deeper than itself. An empty **leaf** heading (no content, no deeper child) remains an error.

## Honest Convergence Signals (v0.33.0)

Four fields report *what* an audit or review round found without changing what the gate counts:
adding them in v0.33.0 moved no gate, and nothing reads them to decide one today. What the audit
gate counts is instead governed by `audit_converge_on` (v0.37.0), which changes what the stored
per-round `clean` flag records — and with it `engine.Converged`, `engine.ConsecutiveClean`, the exit
code of `tp audit --status --check` and `next_action`'s three-state audit precedence, each derived
from that flag.

### `role_streaks` (audit, §2.2)

Emitted on `tp audit <spec> --status` (with or without `--check`) and on
`tp audit <spec> --record <file>` — and nowhere else: not on `tp audit <spec>` prompt emission,
not on `tp audit --merge`, and on no `tp review` mode.

Type: an array of objects, one per role appearing in the **latest** recorded audit round (the panel
the current decision rests on, not every role ever seen).

| Field | Type | Meaning |
|-------|------|---------|
| `role` | string | the role id |
| `consecutive_clean` | int | trailing recorded rounds in which the role is clean |
| `open` | int | that role's open findings in the latest recorded round: non-PASS rows not accepted `wontfix`/`duplicate` with evidence |

```json
"role_streaks": [
  {"role": "spec-coverage", "consecutive_clean": 9, "open": 0},
  {"role": "ax-contract", "consecutive_clean": 0, "open": 3}
]
```

A role is **clean in a round** when it has at least one row in that round and every one of its rows
is PASS. A role with no rows in a round is not clean in it, so its streak ends. A round that
contributes no rows (any of §2.1's four causes) ends every streak at once, as does a round whose
rows all carry no role — the conservative direction, resetting the signal toward "keep auditing".

Order: `spec-coverage` first when present, then the remaining ids in ascending byte order (the
ordinary Go string comparison, not a case-insensitive or locale-aware one), so a non-lowercase id
stays distinct.

Empty form: `[]` — an emitted empty array, never `null` and never an omitted key. Four states reach
it: no recorded round at all; the latest round contributes no rows; the latest round recorded zero
rows; the latest round's rows all carry no role. The array does not distinguish them —
`spec_coverage_clean_rounds` reports `null` in all four. Convergence arithmetic is independent of
the array, so `converged: true` beside `role_streaks: []` is reachable and correct.

Every entry has rows in the latest round, so `open == 0` and `consecutive_clean >= 1` are the same
condition and a role holding open rows always carries a streak of `0`. Both fields are reported on
every entry anyway: the streak separates a lens clean since round 2 from one that went clean this
round, and `open` gives the per-role magnitude on rounds where `divergence` is withheld.
`overlap_report` (`--status`, non-`--compact` only) is unchanged and cannot carry these numbers — it
credits a role only for the non-PASS clusters it contributed to, so the quiet roles never appear in
it.

### `spec_coverage_clean_rounds` (audit, §2.3)

Emitted on the same two outputs, as a top-level field. Type: integer or `null` — the
`consecutive_clean` of the `spec-coverage` entry of `role_streaks`. The key is **always** emitted,
`null` as an explicit JSON null, never an omitted key.

spec_coverage_clean_rounds is null, not 0, when the latest recorded round holds no spec-coverage row.
`null` and `0` are different answers and must not be collapsed: `0` means the role was measured
in the latest round and at least one of its rows is not PASS; `null` means the latest round did not
measure conformance at all, and a driver must never read the resulting absence of `divergence` as
evidence of anything.

Paths to `null`: the round simply carries no `spec-coverage` row (no sub-agent spawned, none
returned, or the merge dropped its file); no round is recorded at all; the auditor corpus holds no
`spec-coverage` role; the role is active but emits no prompt and is named in `skipped_roles` with
`no-checklist-items`; the latest round contributes no rows, recorded zero rows, or holds only rows
carrying no role. tp adds no refusal for any of them and does not judge which occurred. "Contributes"
is §2.1's sense, so a round whose rows are readable but whose stored `roles_hash` is empty yields
`null` even though the file holds `spec-coverage` rows.

**Spec-coverage must answer what it was asked (v1.20.0).** An emission keeps spec-coverage's asked
checklist item ids beside the code roles' pools (carried `finding` items excluded: they stay under the
carried-row rule), and `--record` reports them in `graded` as `spec-coverage N of M`; the pools are
kept beside the round file (`audit-round-<N>.pools.json`), so a re-record grades its new rows against
the same items, and a row naming no role counts for the one pool that asked its id. A round in which
spec-coverage returned no row for some asked id — extra or repeated rows make up for none — is not
clean, and its spec-coverage `consecutive_clean` is 0; a spec-coverage that wrote no rows is `0 of M`,
not clean, while this field still reads `null` for it; `next_action` then opens with the reason. A round asked nothing (`no-checklist-items`)
is clean as before. An audit round recorded since v1.20.0 without an emission of its own is stamped
`unasked: true` and is not clean either: nothing shows what spec-coverage was asked. Rounds recorded
before v1.20.0 carry neither and are not re-judged.

### `divergence` (audit, §2.4)

Emitted on the same two outputs, and only when **all five** conditions hold:

1. `spec_coverage_clean_rounds` is non-null and at least the effective `audit_clean_rounds`.
2. The latest recorded round holds at least one non-PASS row **not** attributed to `spec-coverage`,
   including any row carrying no role.
3. The spec is not stale (the same `stale` both outputs report).
4. The sequence is not converged (the same `converged` both outputs report) — which is what keeps
   the hint from being printed beside an already-open gate.
5. The latest recorded round's stored `roles_hash` equals the auditor-corpus hash computed now.

Conditions 3 and 5 constrain `--status` alone: on `--record` the round is stored with the spec hash
and the corpus hash computed in the same invocation, so both equalities hold by construction. On
`--record` the signal is computed **after** the round is stored, so "the latest recorded round" is
the round just recorded. `--record`'s exhausted-`audit_max_rounds` refusal still exits 4 before any
payload, so no signal is emitted on that path; read it from `--status` instead.

When any condition fails the key is **omitted** — never emitted as `null`. Absence means only that
the five conditions did not all hold. When the object is emitted, all five of its fields are
present; none uses absence to mean zero.

| Field | Type | Meaning |
|-------|------|---------|
| `other_roles_open` | int | count of the non-PASS rows of condition 2 |
| `open_roles` | []string | ids of the roles holding those rows, each once, ascending by the same byte order `role_streaks` uses; `[]` (never `null`, never omitted) when every such row carries no role |
| `unattributed_open` | int | how many of those rows carry no role; `0` when none do |
| `message` | string | one of the three sentences below |
| `hint` | string | the constant below, verbatim |

```json
"divergence": {
  "other_roles_open": 24,
  "open_roles": ["ax-contract", "go-safety"],
  "unattributed_open": 0,
  "message": "spec-coverage clean 9 rounds; 24 findings open from other roles",
  "hint": "spec-coverage is the only role that measures spec conformance; ..."
}
```

The three `message` forms — the round count is always `spec_coverage_clean_rounds` (never the
threshold it was compared against), the finding count is always `other_roles_open`, and
`round`/`rounds` and `finding`/`findings` agree with their numbers:

```
spec-coverage clean 9 rounds; 24 findings open from other roles
spec-coverage clean 9 rounds; 24 findings open from other roles (including 3 with no role, which may be spec-coverage's)
spec-coverage clean 9 rounds; 24 findings open, none attributed to a role (possibly spec-coverage's)
```

The first when `unattributed_open` is 0, the second when it is between 1 and `other_roles_open - 1`,
the third when the two are equal — the state where `open_roles` is `[]`.

`hint` is `engine.DivergenceHint`, emitted verbatim on every round the five conditions hold:

```
spec-coverage is the only role that measures spec conformance; the remaining findings are outside it. Whether they gate this release is the operator's decision, not the agent's — surface it rather than deciding either way; audit convergence counts every non-PASS row the resolved policy does not accept.
```

It names the operator rather than issuing a bare imperative: the reader is usually an agent, and
accepting open findings is a user-approved decision. Whenever `divergence` is emitted over state tp
itself recorded, `next_action` names **another audit round** and never the terminal
proceed-to-release — condition 4 is what guarantees that. Which round-naming form it takes depends on
`audit_converge_on`: under `all`, condition 2's rows also make the latest round unclean, so
`next_action` reads the fix-and-re-audit directive; under `blocking`, a round whose open rows are all
advisory is stamped clean, and `next_action` reads the carried-forward form naming the accepted count
(`N accepted rows carried forward — run the next audit round: …`). Either way `next_action` names the
only step tp can verify, and `hint` names a decision tp cannot execute or record.

### `mechanized_classes` (review, §3.3)

Emitted on `tp review <spec> --record <file>` and `--record-inbox`, and nowhere else — not on `tp review --status` (which
carries no candidate array for it to explain) and not on `tp review --report`.

Type: an array of strings.
mechanized_classes names the candidate classes withheld because they are mechanized, and is [] when none were.
Each class appears once and the array is sorted ascending;
every member equals a valid `checks` entry's `class` and is therefore lowercase kebab-case, so byte
order and a case-insensitive sort cannot differ. It lists the round's mechanize candidates whose
registered check ran in this `--record` (exit 0 or 1), not the whole registered set (read that from
`tp config` or a bare `tp review <spec> --status`); a check that could not run, or never started,
withholds nothing.

`--record` runs the registered checks only when their result can change its output — a candidate
class has a registered check, or the loop is done or at its cap — and then carries
`mechanical_checks` in the `--status --check` shape (`[]` when no task file resolves); a record that
ran none carries no `mechanical_checks` key.

```json
"mechanize_candidates": [],
"mechanized_classes": ["test-inventory"]
```

It is always an array on the output that carries it — `[]` when nothing was withheld, never `null`
and never an omitted key — and the filtered `mechanize_candidates` beside it keeps that shape too.
The same filtering applies to all three of the record path's sinks: the emitted
`mechanize_candidates` array, the register-a-check hint, and `next_action`'s mechanize branch, so a
registered check that ran retires its mechanize candidate and the class is named here instead of
vanishing. A candidate whose check did not run stays a candidate, and `next_action` names that check
to fix instead of a check to register (`fix the registered "<class>" check — it exited 2 and verified
nothing`). At done or at the cap, the first check that failed (`fix what the registered "<class>"
check reports — it exited 1: violations found`) or did not run replaces every import step; SKILL.md's
`next_action` section has the precedence.

### `--compact`

role_streaks, spec_coverage_clean_rounds and divergence all survive --compact, divergence with every field.
That includes `message`, `hint`, and the `spec_coverage_clean_rounds` key when its value is
`null`. `mechanized_classes` survives it too, because `mechanize_candidates` always has. `--compact`
is the mode an agent driver runs in, and these fields are the conclusion rather than a restatement
of it. The audit fields `--compact` already drops — `harness_stale`, `harness_note`,
`overlap_report` — are unchanged.

## Epic Graph (v1.3.0)

The commands that read and write it are the `tp epic` rows of the inventory in [SKILL.md](SKILL.md);
the loop that uses them is SKILL.md's Workflow E.

### The graph file (`.tp/epics.json`)

The file lives in the project layer — the `.tp/` directory at the `.git` boundary, beside
`config.json` — and is committed like it. The plugin's write-deny hook fences it with `config.json`,
so it changes only through the `tp epic` writers.

```json
{
  "version": 1,
  "milestones": [["A", "B", "C"], ["L1", "L2"]],
  "opens_after": {"C": ["A"], "L2": []},
  "gates": {"A": {"members": ["money-type", "rounding"], "deferrable": ["ledger-export"]}},
  "tag_checks": {"ui": {"provided_by": "ui-rule-checker"}},
  "epics": [
    {"id": "money-type", "title": "Money type", "milestone": "A", "tags": ["det"],
     "depends_on": [{"id": "event-store", "why": "amounts are event payload"}],
     "acceptance": "…"}
  ]
}
```

| Key | Shape | Meaning |
|-----|-------|---------|
| `milestones` | list of tracks, each an ordered list of names | a name appears once across all tracks; order matters within a track only |
| `opens_after.<milestone>` | list of milestone names, `[]` allowed (v1.6.0) | the milestones it opens after, of any track; absent, the previous milestone of its track (none for a track's first); written after `milestones`, omitted when empty; `tp epic set opens_after=` replaces the whole map |
| `gates.<milestone>` | `{members, deferrable, threshold, purpose, met, live_holds_on}` | the milestone's **exit** gate, reviewed with it: keyed by the milestone whose epics it lists, not the one it opens; every member must be in that milestone. Every milestone has a gate unit in an epic review, its block listing the effective members, `deferrable`, `threshold` and effective `opens_after`, so editing any of them re-asks it; `tp epic set gates.<m>.<threshold\|purpose\|deferrable\|members>=` edits one gate, carrying `met`: `threshold` and `purpose` as written, an empty value clearing them and a whitespace-only `purpose` counting as unset; `deferrable` and `members` a comma-separated id list or a JSON array of ids (v1.16.1), an empty value or `[]` clearing them (`members` to the implicit list) |
| `tag_checks.<tag>.provided_by` | epic id | every epic carrying the tag must depend on this epic, directly or transitively |
| `tag_checks.<tag>.direct` | `true`, omitted when false (v1.7.0) | every carrier needs a plain direct edge to the provider; a path through other epics does not count |
| `forbidden_edges` | list of `{from, to, why}` (v1.8.0), omitted when empty, written after `tag_checks` | edges that must never exist, checked by `forbidden-dependency`. `from` and `to` are each a selector with exactly one key: `epic` (an id), `milestone` (a name), `tag`, or `track_of` (a milestone name: every epic of the track holding it). A selector with no key, two keys or another key is a schema error, as a value of the wrong type: `tp epic import` exits 2 and every reader of a hand-edited file exits 3. No `tp epic set` key writes it; write it by hand or through `tp epic import`, and every writer carries it |
| `owners` | list of `{handle, name}` (v1.23.0), omitted when empty, written after `forbidden_edges` | the declared set an epic's `owner` names from: `handle` opaque to tp and compared byte for byte, `name` an optional display name; both are content and nothing else about a person is stored. `tp epic set owners=` replaces the whole list. A handle that is blank, carries leading or trailing space, is declared twice or equals another ignoring case is `owner-handle`; dropping a handle an epic still names adds `unknown-owner`, so the write is refused. A rename is one `tp epic apply` file (re-point the epics, then replace the set, linted once after the last row), or three writes by hand: declare, move, drop. A graph without `owners` reads and writes as before v1.23.0: no `owner` key in any read, no `--md` column, nothing owner-related on the dashboard |
| `epics[].id` | non-empty string | opaque and unique in the file; spaces and non-ASCII stay as written |
| `epics[].milestone` | milestone name | required; names one of `milestones` |
| `epics[].tags` | list of strings | opaque to tp, read only by `tag_checks` |
| `epics[].depends_on` | list of `{id, why}` or `{any_of, why}` (v1.7.0) | a plain edge to one epic, or an any-of group of alternative epics, conditions or work; exactly one of `id` and `any_of`, the group with two or more distinct members and one `why`; `why` is required and is content, like `title` and `acceptance` |
| `epics[].live_after` | list of `{id, why}` (v1.38.0), written only when non-empty | epics that must be done before this one goes live, though not before it is built: no reader of the work order reads it (ready, next, critical path, downstream, the map's layout), so the epic is claimed, built and recorded done as before. It holds the release: while a target is not done the epic is red in its milestone's gate, which then is not green and refuses `tp epic gate --met`, and a condition depending on the epic directly refuses `tp epic done`. `tp epic status` lists it under `live_held` and `tp epic export` carries `live_held_by`. `why` is required; a target that names no epic is `dangling-reference`, the epic itself, a plain `depends_on` target of it or a repeated target is `live-after-shape`, and a gate member's target in a milestone that opens after that gate is `live-after-opens-later`. A gate can hand its members' holds to a release condition (`gates.<m>.live_holds_on`, v1.39.0); a `live_after` that no gate holds and no condition carries is the warning `live-after-unenforced`. No any-of groups (spec/backlog/live-after.md) |
| `epics[].description` | string, optional, written only when non-empty (v1.11.0) | markdown content in the epic's own words, never parsed: purpose, scope, non-goals, decisions, open questions; empty or only whitespace is unset. `tp epic set <id> description=<text>` takes short text, an empty value unsetting it, and a `tp epic apply` set row's JSON `value` carries multi-line text with no shell quoting; `tp epic add`, its `--bulk` rows and `tp epic import` take it under the same strict decode. It is in the epic's own review block only (*An epic's description*, below); no lint rule reads it |
| `epics[].root` | boolean, written only when `true` | the epic has no dependency on purpose; `no-dependencies` does not fire on it |
| `epics[].condition` | boolean, written only when `true` | a precondition the operator decides: no bound file, no claim, done only by a done record; refused on an epic with either |
| `epics[].owner` | list of handles, written only when non-empty (v1.23.0) | whose job the epic is, or on a condition who decides it, in the order written and never sorted: the first is the one the dashboard paints. Every handle must be declared in `owners` (`unknown-owner`) and named once (`owner-handle`). `tp epic set <id> owner='["ana","ben"]'` writes it and `[]` unsets it; `tp epic add`, its `--bulk` rows, an apply `set` row and `tp epic import` take it. Separate from `claimed`, which says who is on the epic now and stays free text never matched against handles. Owner gates no command, and it is not in the epic's review block or the `tp epic scope` fingerprint: setting or moving one re-asks no review unit |
| `epics[].estimate_minutes` | integer, written only when set | the epic's estimate; with none, the sum of its bound tasks' estimates when every one has one |
| `epics[].claimed` | `{at, by}` | written by `tp epic claim`; ignored while a file is bound |
| `epics[].done` | `{at, evidence}` | written by `tp epic done`, only on an epic with no bound file |
| `gates.<milestone>.threshold` | string | the exit condition in the operator's words, written before the work |
| `gates.<milestone>.purpose` | string, optional (v1.9.0) | why the milestone exists, in the operator's words, kept apart from the threshold; `tp epic set gates.<m>.purpose=<text>` writes it and an empty value clears it; empty or only whitespace counts as unset everywhere. It enters the `tp epic scope` fingerprint and reaches only graph roles with `purpose: true`; no lint rule reads it |
| `gates.<milestone>.met` | `{at, evidence, threshold}` | written by `tp epic gate --met`, copying the threshold it was judged against |
| `gates.<milestone>.live_holds_on` | string, optional (v1.39.0) | a condition epic that carries the gate's members' `live_after` holds, for a project whose release is a condition rather than this gate: the gate's colour, its `--met` record, its member count and its scope ignore those holds, so the milestones opening after it can open, and the named condition's `tp epic done` is refused, and the condition is not actionable (`live_held`), while an effective member (deferrable ones left out) is live-held. Unset, the gate holds them itself. A value naming no epic, or an epic that is no condition, is `live-holds-on` |
| a task file's `epic` | epic id, top-level | binds the file (v1.5.0): `tp init --epic`, `tp set --epic` (`""` removes it); refused for an id the graph does not hold, a condition or a done epic. `tp import` keeps it with its `bound_at` when the document has no `epic` key, as it keeps `workflow`, and keeps `bound_at` when the document names the same epic; a document naming another epic is refused at exit 1 and nothing is written (v1.8.0). A target task file that exists and cannot be read is refused at exit 3, `--force` included, since neither its binding nor its workflow could be kept (v1.22.1) |
| a task file's `bound_at`, `imported_at` | RFC 3339 UTC, top-level (v1.8.0) | the time the file was bound and last imported; see *The task file's two times* |

Any key outside this schema is the lint error `unknown-key`. The writers rewrite the file with
2-space indentation, leave `<`, `>` and `&` unescaped and omit an empty list (`depends_on: []`) and
`root: false`, so a file already in that form, loaded and written unchanged, is byte-identical. The
file's **revision** is the lowercase hex SHA-256 of its bytes, and the empty string when it is absent;
every graph writer prints the revision it left and takes `--if-revision`, and `tp epic lint` prints
the one it read. `tp epic set opens_after=` and `milestones=`, `tp epic milestone add` and
`tp epic import` also print, after `revision`, `ancestry_changed: [{milestone, lost, gained}]`
(v1.6.0): each milestone of the old graph whose transitive openers, defaults applied, the write
changed, in the new graph's track order and then milestones only the old graph listed; `lost` in
the old order, `gained` in the new; `[]` when none moved. A milestone the write adds is not
listed, so a first write of `milestones`, or an import into a project without a graph, prints `[]`.

**Operator-timed start: depend on a condition.** An epic that must not start until the operator says
so, though nothing in the work holds it back (work meant to begin one lead time before a date only
the operator knows), takes a plain `depends_on` edge to a condition epic whose `why` says what the
operator is waiting for. The epic stays out of `tp epic ready` until `tp epic done <condition>
--evidence "…"` records the decision; while the condition is `actionable` it is listed in
`operator.conditions`, so the decision waits where the operator looks. One condition can time several epics. There is no separate start
field: the condition is the decision, its done record is when and why it was taken, and every
reader of the graph already treats it as a dependency.

**Any-of groups** (v1.7.0). `{"any_of": ["A", "B"], "why": "…"}` is stored with no `id`. A group's
identity is its member set, in any order. `tp epic link <from> --any-of <csv> <why>` adds a group, or replaces the `why` of the
group with that member set (`action: replaced`); a different set is a new group, the members stored
distinct in the order given. `tp epic unlink <from> --any-of <csv>` removes the group with exactly
that set, else exits 4; a plain `unlink` of an id that is only a group member exits 4 with a hint
naming the group and its `unlink --any-of`. `tp epic set <id> depends_on=`, `tp epic add`, its
`--bulk` rows and `tp epic import` take group entries under the same strict decode. A group
membership makes the member a dependency of its epic for `tp epic remove`, which without `--force`
refuses and names the dependent; with `--force` a done member drops its whole group (it was
satisfied), an undone member leaves it, a group left with one member becomes a plain edge keeping
its `why`, and a group that then names a member the epic has a plain edge to, or repeats another
group's member set, is dropped as implied. Done there is the removed epic's own `done` record.

`claimed`, `done` and `met` are written by their commands and by `tp epic import`, the migration; a
writer that replaces a whole object (`add`, a `--bulk` row, `set gates=`) carries them over and
exits 2 on a payload naming them. A file without the v1.5.0 keys reads as before.

### One atomic graph write (`tp epic apply`, v1.7.0)

`tp epic apply <ndjson>` applies a payload of rows, one JSON object per line, to one graph under one
lock, in file order, and lints the after-state once against the before-state, the rule every writer
uses: all rows are written or none.

| Row | Does |
|-----|------|
| `{"op":"add", "epic":{…}}` | adds the epic, or replaces the one with its id, as a `--bulk` row (`claimed` and `done` exit 2) |
| `{"op":"link", "from":…, "to":… \| "any_of":[…], "why":…}` | `tp epic link`, a plain edge or an any-of group |
| `{"op":"unlink", "from":…, "to":… \| "any_of":[…]}` | `tp epic unlink` |
| `{"op":"set", "id":…, "field":…, "value":…}` | `tp epic set <id> <field>=<value>` |
| `{"op":"set", "field":…, "value":…}` | `tp epic set <key>=<value>`: `milestones`, `opens_after`, `gates`, `gates.<m>.<field>`, `tag_checks`, `owners` |
| `{"op":"remove", "id":…, "force":bool}` | removes the epic and its gate memberships; with `force` also the edges into it and its groups, as `tp epic remove --force` |
| `{"op":"rename", "from":…, "to":…}` (v1.39.0) | `tp epic rename <from> <to>`; later rows name the epic by `to`, the action is `renamed`, and the payload gains the command's `renamed`, `task_files` and `mentions`, each bound file rebound once, to its last name (none when renamed back); only a payload holding a rename row reads the bound task files. Under `TP_UNATTENDED` the whole of `tp epic apply` is fenced, so a rename row escalates as `other` |

A `set` row's `value` is the text after `=`: a JSON string is taken as its text, any other JSON value
as written, so `"value":[["A"]]` and `"value":"[[\"A\"]]"` are one row. Of an unlink and a link of
one edge, the later stands. The only failures at a row are a subject absent at that row — the `from`
of a link or unlink, the `id` of a set or remove — and an unlinked edge or group absent at that row;
each exits 4 as `payload line <n>: <error>`. Every reference inside a row (a link's `to`, an add's
`depends_on`) and every other check waits for the one lint, so a row may name an epic a later row
adds, and an error only an intermediate state holds is not refused. A remove without `force` of an
epic something depends on fails no row: the edge it leaves is a `dangling-reference` unless a later
row removes it. A refused after-state exits 1 naming, after each error, the payload lines of the
rows that name its epics (`payload lines 2, 3`). A malformed row, an unknown `op`, and an `add` of an
id an earlier row `remove`s (an add already replaces by id) exit 2 naming the line, before the graph
is read. Records (`done`, `claim`, `gate --met`) and `import` are not rows.

It prints the writers' payload with `ancestry_changed` (`[]` when no row moved a milestone's
ancestry). `--dry-run` prints the same payload, `revision` the file's unchanged one, plus
`rows: [{line, op, action}]` — `added` or `replaced` for an add or link, `removed` for an unlink or
remove, `set` for a set — and writes nothing, refusing as the write would. `--if-revision` refuses a
graph that moved (exit 4); under `TP_UNATTENDED` it exits 2 like every graph writer.

### Lint rules (`tp epic lint`)

`tp epic lint` reads the file and writes nothing. Its payload is `{errors, warnings, findings[],
revision}`, each finding `{rule, severity, epics, message}`, `severity` `error`, `warning` or `info`
(v1.6.0: a choice the graph states outright, counted in neither total and never exiting 1), `epics`
the sorted ids it names. Every writer runs the error rules over the file as it would be after the
write and refuses one adding an error; an error's identity is its rule, its sorted epic ids and the
milestone, gate or key names it involves, so an error already in the file does not block an
unrelated write. A refused write carries one hint per distinct broken rule, joined by `; ` in the
order the errors come (a `--bulk` refusal keeps its row hint). A write that shrinks a cycle, of
epics or of `opens_after` milestones, adds no error and passes. The refusal names each added error
as `rule [epics] (message)`, the brackets left out for one that names no epic. Every rule but the
two cycle rules reports one finding per offending item.

| Rule | Severity | Fires when |
|------|----------|------------|
| `any-of-shape` | error | a `depends_on` entry carries both or neither of `id` and `any_of`, a group has fewer than two distinct members, a group sits beside a plain edge to one of its members, or two groups of one epic have one member set (v1.7.0) |
| `cycle` | error | the dependency graph has a cycle, an edge to any member of a group counting (a group naming its own epic is a self-loop); one finding per strongly connected component |
| `dangling-reference` | error, or warning for a `forbidden_edges` `tag` selector | a `depends_on` id or group member, a gate member or deferrable, or a `provided_by` names no epic; a `gates` key names no milestone; v1.8.0: a `forbidden_edges` selector naming nothing the graph holds, one finding per selector (`forbidden_edges[i].<from\|to> <key> "<v>" names no epic\|milestone`) — an `epic`, `milestone` or `track_of` selector is an error, a `tag` no epic carries a warning |
| `duplicate-name` | error | an epic id or a milestone name appears twice |
| `unknown-key` | error | a key outside the graph file's schema |
| `missing-why` | error | an edge or an any-of group has no `why`, or one that is empty once trimmed; a group needs one `why`; a `forbidden_edges` rule needs one too (`forbidden_edges[i] has no why`, v1.8.0) |
| `unknown-milestone` | error | an epic's `milestone` is absent or in no track, or an `opens_after` key or value names a milestone in no track |
| `later-milestone-dependency` | error | an epic depends on one in a later milestone of the same track; edges across tracks are free; `opens_after` does not change it. An `any_of` group is one finding only when every member is in a later milestone of the track, its message naming each member's milestone; one member that can be done first leaves it clean (v1.7.0) |
| `gate-member-outside-milestone` | error | a gate member or deferrable epic is not in that milestone |
| `gate-member-deferrable` | error | a gate lists an epic both in `members` and in `deferrable`; a deferrable epic never holds a gate (v1.6.0) |
| `unprovided-tag-check` | error | an epic carries a tag whose `provided_by` is not in its transitive dependencies, or, under `"direct": true`, not a plain direct dependency; the provider itself is exempt. A provider counts through an any-of group only when every member is the provider or depends on it, by the same rule at every level; under `direct` a group never counts, even one holding the provider |
| `forbidden-dependency` | error | for each `forbidden_edges` rule, each direct edge and each any-of member from an epic its `from` selects to one its `to` selects; one finding per edge, `epics` the two ends, message `<from> depends on <to>[ through an any-of group], which forbidden_edges[i] forbids: <why>`. A path through other epics is not checked. A write adding one is refused with the rule's hint (v1.8.0) |
| `unknown-owner` | error | an epic's `owner` names a handle `owners` does not declare; one finding per epic and handle, in graph order. A write adding one is refused, so a handle still named cannot be dropped from the set (v1.23.0) |
| `owner-handle` | error | a handle that would let one person be two: an `owners` entry whose handle is blank, carries leading or trailing space, repeats an earlier one, or equals an earlier one ignoring case (one finding per entry, the first shape that applies), or an epic naming one handle twice in its `owner` (v1.23.0) |
| `opens-after-cycle` | error | `opens_after`, track defaults applied, has a cycle, a self-reference included |
| `opens-after-not-list` | error | an `opens_after` value is null or not a list, which only a hand edit writes: `tp epic set` and `tp epic import` refuse it, and every other reader than `tp epic lint` exits 3 on a non-list value (v1.6.0) |
| `dependency-opens-later` | error, or warning when no gate member reaches the epic | a cycle of the milestone wait graph over the tracked milestones: a milestone's opening waits on the gate of each milestone it opens after, transitively over the effective `opens_after`, and a gate waits on the opening of each other milestone an undone epic of which an effective member reaches through `depends_on` and epics without a done record, a condition like any epic. No gate on the cycle can go green; one finding per cycle, in canonical rotation, its message naming the milestones in order and, per gate-to-opening edge, the members, the epic they reach and the path; `epics` those members and epics. The refusal hint names one edge: `move <epic> to a milestone that opens no later than "<gate>"`. Reach runs through not-done epics only, so a plan's progress never adds a cycle: a graph write can, and is refused, and a `tp epic done --undo` can, which is written and then reported. With no member reaching an epic of a milestone opening after the gate's, each other epic of such a milestone reaching it is a warning, one per epic and target: it can finish once that milestone opens. An edge `later-milestone-dependency` reports is left to that rule and not followed (v1.6.0). An unsatisfied `any_of` group a gate member reaches is an error when no member can be done while that gate is not green: each member waits through its own opening, and through other gates as far as the wait graph reaches, so members that wait only through each other count. One finding per epic and member set, its message naming the gate, the group, the member reaching it with its path and the opening each member waits on; `epics` the reaching members and the group's members; the refusal hint offers to move the group's first member. A group member in a later milestone of the same track is followed here, since the group is legal while another member is not (v1.7.0) |
| `deferrable-required` | warning | a gate's deferrable epic without a done record that an effective member without one reaches through plain edges and epics without one: the gate cannot go green without it, so the deferral changes nothing. One finding per gate and deferrable, `epics` the deferrable, the first member reaching it in gate order and every direct requirer; its message names the gate, every direct requirer — each epic of the required set (the not-done members and the not-done epics they reach by plain edges) whose own plain edge names the deferrable, in graph order, counted past three as `4 (a, b, c, …)`, since fixing one path leaves the warning standing while another requirer remains — and, as an example, that first member's shortest path (`m -> x -> d`). A deferrable no member reaches that way but a member names in `live_after` (v1.38.0) is reported too, naming that member. An epic the gate lists both as member and as deferrable is `gate-member-deferrable`'s; an `any_of` alternative is not followed, since choosing the other option leaves the deferrable free. It reads the graph alone, so it can differ from `tp epic scope`'s `deferrable_in_closure`, which derives done from bound task files too: a deferrable whose requiring work is finished in a task file but not yet closed in the graph is still this warning and no longer a scope row (v1.10.0) |
| `no-dependencies` | warning | an epic outside the first milestone of its track has no dependencies, an any-of group counting as one, and is neither marked `root: true` nor a condition |
| `root-with-dependencies` | warning | an epic marked `root: true` has dependencies, an any-of group counting as one |
| `thin-why` | warning | a plain edge's `why`, case-folded and split into words, is non-empty and occurs as a run of whole words in the target epic's id or title; an any-of group has no one target and is not checked |
| `gate-threshold-unwritten` | warning | a gate with no `met` record carries a threshold that is a placeholder: its trimmed text matches `.tp/config.json`'s `epic.threshold_placeholder`, or, unset or empty, the default `(?i)^(?:\[[^\[\]]*\]\|<[^<>]*>\|TBD\|TODO\|TBC)$` — `[threshold]`, `<exit condition>`, `TBD`, `todo` and `Tbc` match; `draft: 80% pass`, `[a] and [b]` and `TBD by Friday` do not. A project pattern replaces the default rather than joining it; an absent or blank threshold is never a placeholder. One finding per gate, in milestone name order, naming no epic, its message the `tp epic set gates.<m>.threshold=<text>` that fixes it (v1.8.0). Writers do not refuse it, and it is no mechanical check |
| `gate-empty` | warning | a tracked milestone holding epics whose gate has no effective members and no threshold while a milestone opens after it (effective `opens_after`): a gate that names no members leaves conditions and deferrable epics out, so a milestone holding only a condition is green at once and what opens after it waits on nothing. One finding per milestone, in track order, `epics` the milestone's epics, its message naming every milestone opening after it and the fixes (`gates.<m>.members=`, a threshold, or a trigger condition moved into the milestone that opens after it, named). A milestone with no epics, or whose epics are all conditions with a done record (a trigger that has fired), is not reported (v1.16.1) |
| `partial-parallel` | warning, or info when the milestone has an `opens_after` entry | a milestone does not open after an earlier milestone of its track, even transitively, yet some of its epics depend directly on that milestone's epics, or on an `any_of` group whose every member is one of them (v1.7.0); one finding per pair, `epics` those dependents |
| `gate-held-by-condition` | info | effective gate members reach an undone condition of another milestone through epics without a done record; one finding per gate milestone and condition, `epics` the condition and every member reaching it, one example path in the message. A condition in the gate's own milestone, the trigger of a trigger-led milestone, is not reported (v1.6.0). An `any_of` group an epic so reached depends on is one finding, named "one of {A, B}", only when every member is an undone condition outside the gate's milestone, `epics` its members and the gate members; the walk does not go on through a group (v1.7.0) |

`tp epic review` runs the error rules over the whole file at every emission as `mechanical_checks`
and names their slugs in `mechanized_classes`, withheld from the role prompts.

### State directory (`.tp/epic-review/`)

Each review slice has its own directory, `.tp/epic-review/<key hash>/`, where the key hash is the
lowercase hex SHA-256 of the slice kind, a NUL byte and its value — so `--milestone A` and
`--epic A` never share a directory and no id reaches the file system. An unnamed `--epics` set's
value is its sorted, de-duplicated ids joined by NUL; a `--name`d set's is its name, under a kind of
its own, so the set may grow without changing directory. `--status` names it as
`state_dir`.

| File | Written by | Content |
|------|------------|---------|
| `snapshot-round-<N>.json` | emission | each unit's hash and block text as round N read it, and each slice milestone's purpose as `purposes` (v1.9.0); a unit's hash covers its own block and, for an epic, the blocks of its direct dependencies, an any-of group's members included (v1.7.0), a dependency's without its description (v1.11.0); per epic unit, `own_rests` and `tails` (v1.11.0) hash its own block without the description and the dependency blocks its hash covers |
| `round-<N>.ndjson` | `--record` | the round's findings, each with `severity`, `finding`, `location` (`epic:<id>`, `gate:<m>` or `scope:<m>`) and `evidence`; `--resolve` writes dispositions into the last one |
| `key.json` | emission (v1.5.0) | the slice's key, `{kind, value?, ids?, name?}` with `kind` one of `epic`, `milestone`, `epics`; `tp epic export` lists it |
| `grant.json` | `--grant-round` (v1.7.0) | `{round}`, the one round past the cap the operator granted; recording that round spends it |

From round 2 a unit whose hash equals the round before's and that holds no open finding is carried
and not asked; a unit with no recorded hash is asked and makes the slice stale. The hash covers the
unit's own block and its direct dependencies' blocks, never the role's text: a change to a role's
instructions, from a new tp or an edited role file, reaches a carried unit only once its hash or its
gate purpose changes (seen in v1.11.0's field run,
`spec/1.11.0-measurements.md`). Convergence and the
cap resolve `review_clean_rounds`, `review_converge_on` and `review_max_rounds` from the project
layer over the built-in default, with no task file layer. A round counts as clean when none of its
rows is open and blocking, as in `tp review`: a row resolved `wontfix` or `duplicate` is closed, and
one resolved `fixed` changed the graph, so the slice is stale until a later round reads the change.
A slice at its cap that is stale is `grantable` (v1.7.0): `tp epic review <slice> --grant-round`, the
operator's decision, lets it emit and record one more round with the ordinary carry and no special
prompt, and recording that round spends the grant. It prints `{state_dir, round, next_action}`; a
slice below its cap, unchanged since its last round, done, or already granted exits 4 and writes
nothing, and it takes one slice at a time, no other mode beside it (exit 2).
`--status` (v1.8.0) also prints `stale_units`, the unit keys (`epic:<id>`, `gate:<m>`, `scope:<m>`)
whose hash differs from the last recorded round's snapshot, in slice order — `[]` on a fresh slice,
every unit before a round is recorded; since a unit's hash covers its dependencies' blocks, editing an
epic names every unit whose hash covers it — `purpose_stale_units` (v1.9.0, below), `open_by_role`, the
last round's undisposed findings counted by role (`unattributed` for none), summing to the same
total as `open`, `max_rounds`, the resolved cap or `null` uncapped, and `grants_spent`, the recorded
rounds past the cap, and `asked_block_bytes` (v1.11.0, *Prompt size* below).
With no `.tp/epic-reviewers/` the four built-in graph roles run (`dod-satisfiability`,
`why-auditor`, `phase-economist`, `gate-scope`); a populated directory replaces them, and `--role`
naming a built-in graph role such a directory lacks exits 2 saying so, with the way to add it
(re-eject, or copy the file). From round 2 the built-in `regression` role, which reads `epics` and
`gates` only, is appended whenever an epic or gate unit changed (other than in its own description
alone, v1.11.0: *An epic's description*, below) or the round before resolved a
finding on one `fixed`; when that round left nothing open on an epic or gate unit and fixed no
blocking finding there, regression is the only role asked those units, beside the roles a scope unit
or a changed purpose asks (below). A scope unit's change or fix never appends regression.

**The gate taken whole (v1.9.0).** A slice that asks `gate:<m>` also asks `scope:<m>`, after every
gate unit, while the gate has a `threshold` or a `purpose`; with neither there is no scope unit, and
writing either later creates it. Its hash is the `tp epic scope <m>` fingerprint, and its block holds
only what that fingerprint covers, every part blind to status: the sorted members, the sorted
deferrables, the threshold, the purpose and the sorted ids of the closure, on a line labelled
`closure (status-blind):`. Closing an epic is progress and never re-asks it. A scope unit is asked of
the roles whose `units` list `scope`, in every round, a regression-only one included; a finding on it
resolved `fixed` re-asks it of them with that finding to confirm, and a block that changed is shown
once, as the asked unit, followed by the change itself: each of `members`, `deferrable`,
`threshold` and `purpose` that differs, old → new, and the closure as `+id` added and `−id` removed
(epic and gate units keep the before-and-now copies regression reads). An open finding on a unit of
a kind the corpus no longer reads refuses the emission at exit 4, naming the unit, the row and the
kind, until a role reading that kind is restored or the row is dispositioned with `--resolve`. Known limit: an edit inside the closure that leaves
its id set, the members, the deferrables, the threshold and the purpose unchanged — a rewritten
acceptance or why — does not re-ask the scope unit; the epic units it changes are re-asked as
before. The gate's purpose is what scopes missing work: a purpose that names what the milestone
releases has that release's obligations checked against the closure's acceptances, and without one
`gate-scope` judges only against the threshold. `gate-scope` reads the gate against what the
threshold and the purpose name; it is not a domain audit of each named obligation. The first
emission after an upgrade to v1.9.0 finds one new, so stale, scope unit in every slice whose gate
has a threshold or a purpose under a corpus with a scope role, the built-in one included; a slice
already at its cap is then `grantable`, each needing its own `--grant-round`, which the cap does not
waive.

**Which units a role is asked.** A graph role file's optional `units` lists the unit kinds it is
asked, a non-empty list drawn from `epics`, `gates` and `scope`; absent, it is `epics` and `gates`.
A kind no role of the resolved corpus lists produces no unit of that kind at all — no `scope:<m>`
under a corpus with no scope role, no `gate:<m>` when every role lists only `epics` — and every
reader resolves it the same way: emission, carry, `--status` and `--check`, the batch rows, `tp epic
export` and the dashboard; a corpus that cannot be read is an exit-3 error in each. Each role is
asked the asked units of its kinds only: the "no gate unit is asked" line, the carried-gate blocks
and the carried-by-key list follow its kinds, as the finding contract's locations do, and the
mechanized-classes line reaches only roles that read epics or gates. A role asked no unit of its
kinds gets no prompt and is named in `skipped_roles` with reason `no-units`. An emission whose
listed units include one no prompt asks is refused at exit 4 naming it, so a round can never record
a unit nobody read. A round in which no role is asked anything prints `next_action` naming
`--record-inbox`, which records it empty and needs no file. Re-emitting an emitted round that is
not yet recorded is guarded as spec review's is (v1.10.0): the round snapshot stores the emitted
panel (`roles`: each role's id, the sha256 of its role file, CRLF-normalized, `builtin` for
regression, and its `output_path`, relative to the repository root when it lies under it, so a
moved repository, a clone or another worktree still finds it, and as given otherwise) beside the
units, blocks and purposes, and a re-emission compares the stored emission with the rebuilt one over
the whole panel, whatever `--role` it names. An emission made inside a `tp run` unit stores the
round directory's part paths. Identical, it is idempotent; different — a unit added, removed or
changed, a purpose changed, a role added or removed or its file edited — it exits 3 naming the
round and what changed, each list counted past three (`units changed: 12 (a, b, c, …)`). The guard's
refusal, the frozen `--resolve` below and a batch's `emission-changed` reason end in one shared
sentence naming the two ways forward: record the round as emitted with `--record-inbox`, or, as the
operator's decision, discard it with `tp epic review <slice> --discard`, then emit again. `--discard`
removes the emission's snapshot and exactly the files its stored panel named, says so on stderr and
emits nothing; it exits 2 under `TP_UNATTENDED` (`discard-emission`), 4 with no unrecorded emission,
and 2, tp epic review's invalid-combination code, beside a batch flag or `--record`, `--record-inbox`,
`--resolve`, `--resolve-all`, `--status`, `--check`, `--history`, `--of-epic`, `--report`,
`--grant-round`, `--role` or `--force`. Spec review
spells the same decision `--force`; epic review cannot, because a discard there must be possible
without a new emission while dispositions are frozen, so `--force` keeps its v1.9.0 meaning,
re-resolving beside `--resolve`/`--resolve-all`; anywhere else it exits 2 (`--force only re-resolves
on epic review (with --resolve or --resolve-all); to discard an unrecorded emission use tp epic
review <slice> --discard`). Editing the graph while a round is out can leave `--discard`, the
operator's decision, as the only way forward. A tp upgrade between
an emission and its re-emission that ships changed built-in role files changes their hashes, so the
guard fires on it. A snapshot from before v1.10.0 holds no `roles` and is compared on the units,
blocks and purposes it holds, and `--discard` over it, holding no stored paths, removes the
round's inbox files by name (`<state dir>/inbox/*-r<N>.ndjson`), the upgrade window's fallback only.
Progress is no change: blocks and the scope fingerprint are blind to status, so closing work
between an emission and its re-emission refuses nothing. Dispositions are frozen while a round is
out: `--resolve` and `--resolve-all` address only the last recorded round, the one the emitted round
was built from, and while that emission is unrecorded they exit 3 and write nothing; once it is
recorded a disposition takes effect from the next round, and after `--discard` it goes through at
once. A disposition therefore never changes an emission behind the prompts already handed out.
Emitting many slices at once (`--milestones`, `--all`) freezes each slice's dispositions until that
slice is recorded or discarded, and a discard covers one slice at a time. An empty hand-made
`--record` file is refused (exit 3) for a round whose emission named role files, since it would
record roles that never ran as having found nothing; `--record-inbox` proves they ran. A round with
no emission, an empty panel or a snapshot from before v1.10.0 still records an empty file. A
row of the last recorded round with no resolution on a unit the slice no longer holds — an epic
deleted, or moved out of the slice — refuses the emission at exit 4, naming the rows, with
`--resolve` as the way out; a row resolved `fixed` there passes, since moving or deleting an epic
is the normal fix. The built-ins: `dod-satisfiability`
and `why-auditor` keep both default kinds, `phase-economist` takes `epics` alone with
`purpose: true`, and `gate-scope` takes `scope` alone with `purpose: true`; the gate questions
`phase-economist` used to ask moved to `gate-scope`.

**The purpose (v1.9.0).** A role file's optional `purpose: true` gives the role, once, a header
naming the purpose of each milestone its asked units belong to that has one; a role whose only kind
is `scope` reads it in the scope unit's block instead. The round snapshot keeps each slice
milestone's purpose (`purposes`); when a milestone's purpose changes, removal included, since the
last recorded round, every unit of that milestone of a purpose role's kinds is asked of that role
again, although its hash is unchanged, with the earlier decisions on it. That is no unit change: it
appends no regression role and sets no regression-only round. The cost has a fixed shape: writing or
changing a purpose re-asks `phase-economist` over every epic of the milestone, a full panel's worth
of that role for the milestone, besides `gate-scope` over the scope unit. Until such a round is
recorded, `--status` lists those units in `purpose_stale_units` (`[]` when none; a unit already in
`stale_units` is not repeated), the slice is `stale`, so neither converged nor done and, at its cap,
`grantable`, and the batch `--status` rows and `tp epic export`'s slices carry the same
`purpose_stale_units`. A snapshot written before v1.9.0 holds no purposes, which reads as none set,
so an upgrade that writes no purpose re-asks nothing. The switch is per role: a purpose reaches only
the roles whose file says `purpose: true`, the price of keeping it away from the roles no trial gave
it to. A custom or ejected corpus gets these mechanisms, not the built-in text: a corpus ejected
before v1.9.0 keeps the old `phase-economist`, gate focus included, and has no `gate-scope` until it
is ejected again or the file is added.

**An epic's description (v1.11.0).** `epics[].description` is part of the epic's **own** block only:
its last section, after the edges, a `description:` line, then each line of the text indented two
spaces, a blank line left empty and the text's surrounding blank lines dropped; a `description:`
line anywhere else, such as inside a multi-line acceptance or why, is a continuation line. Writers
store it with CRLF line ends turned to LF, so one text is one description. It is in that epic's unit
hash, and editing it re-asks that epic and nothing else. Where the epic is another epic's dependency
— in that epic's hash and its context — its block appears without the description: a dependent
relies on what the dependency delivers, which is its acceptance. An epic with no description, or an
empty or whitespace-only one, renders the block bytes v1.10.0 rendered, so no hash moves on upgrade.
The `tp epic scope` fingerprint, the `scope:<m>` unit's hash and block and the scope context a scope
role reads never contain a description: a description is not scope. In a prompt the asked epic's
description is shown in full, uncapped, inside its block, every line indented, so no text line can
close the block's `---` frame; context epics, full or brief, show none, and `gate-scope`'s prompt
holds none. Writing a description is authoring, not a change for regression: a unit whose only
difference from the round before is its own description is asked again of the roles reading its
kind but appends no regression role, and a regression-only round still asks it of them, as a purpose
change asks purpose roles. That difference is told by hash, never by the text's shape: the unit's
hash moved while its `own_rests` and `tails` hashes match the snapshot's (against a snapshot from
before v1.11.0, which holds neither, the block before must equal the own block without the
description), so an acceptance or why that merely looks like a description section is a change. A
finding on it resolved `fixed` appends regression as before. Regression's `Changed since round N:`
lists each changed unit in its own form: the block as that round read it and as it reads now, or,
for a description-only change, the description's line diff in hunks (`- ` removed, `+ ` added, one
unchanged line on either side of a change, `…` for each run of unchanged lines left out). The hand-off context compares a
changed title and acceptance with the ones the round before read, so a description naming an epic
hides no hand-off. `--history` reads a description edit as a change of the field `description`,
never its lines as fields or edges. The built-in `dod-satisfiability`, `why-auditor` and
`phase-economist` read a description, when the asked epic has one, as the primary text of the epic
under review: whether the acceptance satisfies its purpose and scope, whether the edges' whys agree
with its decisions, whether the placement fits its purpose. The acceptance stays the contract the
gate checks; whatever a description says about the acceptance or an edge is checked against them
wherever it is said, an open-questions list included, and a conflict is a finding. A missing
description is not a finding, and an open question that leaves the acceptance and the edges as they
stand is not reported back.
`gate-scope` does not read it. A corpus ejected before v1.11.0 gets the text in its blocks and none
of these instructions until it is ejected again. What belongs in a description is intent, scope,
non-goals, decisions and open questions; behaviour written there is re-reviewed on every edit and
ages as unbuilt spec text does, and every description edit is a round against the slice's cap.

**Prompt size (v1.11.0).** The cost of descriptions is shown, not capped. A slice's `--status`, and
each batch `--status` row, prints `asked_block_bytes`: the bytes of the blocks of the units a round
would ask now, the carry's asked units and the purpose-stale ones. Before the first round it counts
every unit's block; it is `0` when nothing is stale, after a recorded round with no change since, and
on a batch row the graph no longer holds. It is a proxy, available before anything is emitted, which
matters because an emitted round is frozen and taking it back is the operator's `--discard`: it
counts no instructions, context or contract, and each role reads only the units of its kinds. The
emission reports each role's real size as `prompt_bytes`, the byte length of `prompts[].prompt`,
printed before it. `tp epic review` has no compact form, so `--compact` drops neither key. On a large
slice, emit `tp epic review <slice> --role <id>` once per sub-agent rather than reading the whole
emission: an identical re-emission is idempotent, so each call prints only that role's prompt over
the same round. A prompt that grows too large is answered with a smaller slice (`--epics … --name`),
not a cap; the peak is the first pass, since describing a whole milestone re-asks every epic of it
at once.

Each prompt reads, in order: the role's instructions, the asked units (and, for each of its kinds of
which none is asked, a line saying that kind's questions do not apply), a purpose role's purpose
header, the earlier rounds'
`wontfix`/`duplicate` decisions on them with their round and evidence, the role's focus questions
and any round input (regression's fixed findings, each asked epic or gate unit whose own block
changed shown as the round before read it and as it reads now, a scope role's fixed findings and
each changed scope unit's field-by-field change, and the blocks of the epics a changed unit's title or
acceptance newly names, the work the change hands on; a name the unit's text already held is not
shown), the output contract and the file to write, then
the context, and a last line repeating the row keys and the file. A role file's optional `context`
key scopes that context: `neighbours` (the default) shows every epic one edge away in either
direction, `dependencies` only the epics an asked unit depends on, and `neighbours-brief` (v1.7.0)
each dependency's full block and each dependent as its id, title, milestone and its edges into the
asked units with their whys, in every round (the regression role's own prompt keeps every neighbour
in full); `dod-satisfiability` and `why-auditor` ship with `dependencies`, and
`phase-economist` with `neighbours-brief` (an ejected copy keeps the value it was ejected with).
An any-of group's every member is one edge away from its epic (v1.7.0): asking the epic shows the
members as dependencies, asking a member shows the epic as a dependent, its brief listing the group
as `one of {A, B}: <why>`.
A carried gate's block is shown read-only in the context of every prompt whose role takes gate
units, and the carried units no block shows are listed by key. A prompt asking `scope:<m>` adds, as
context and never in a hash, the live `tp epic scope <m>` measurement: the members by mode and
count, then every closure epic and every epic of `<m>` outside the closure once, by its title and
full acceptance, marked `member`, `any_of`, `deferrable`, `outside`, `condition` or
`no_dependents`, with its edges by id to the other epics shown and no why (an edge to a done epic is
left out), then the shrink rows, `deferrable_in_closure`, `holds_opening` and the critical path by
count; done epics and other milestones' epics outside the closure are not shown. Each prompt's `output_path` is the absolute `<state dir>/inbox/<role>-r<N>.ndjson`
in the slice's inbox (v1.7.0; until then a cwd-relative `epic-review-<hash prefix>-r<N>-<role>.ndjson`),
the same path the prompt names; inside a `tp run` unit it is the `$TP_ROUND_DIR` path instead.
The emission creates the inbox and removes nothing in it, so an identical re-emission and per-role
emission keep a file a role already wrote; only `--discard` removes the round's files. `.tp/.gitignore` ignores every inbox (`epic-review/*/inbox/`), and the
plugin's write-deny hook lets exactly that name through, for any writer, when the path's physical
form (symlinks resolved; a `..` segment or a symlink at the name is refused) is that name too;
every other path under the state directory stays refused. Spec review's and audit's output paths
keep their relative form.

**Recording the inbox (v1.10.0).** `tp epic review <slice> --record-inbox` records the in-flight
round from the files its emission named: one per role of the panel the snapshot stores, at the
`output_path` stored there (a relative one resolved against the repository root), read in panel
order through the reader `tp review --merge` applies to the role parts a `tp run` record unit
merges. Each row is stamped with its file's `role`, so `open_by_role` counts no inbox row
`unattributed`; a row naming a different role is refused. Missing files are refused at exit 3 as
`no findings file from roles a, b, c in <inbox dir>`, the hint naming the command (run those roles'
prompts, each writing its file, empty when it finds nothing, then `--record-inbox`), since the
contract asks a role that found nothing for an empty file; so is a round that was not emitted or
whose snapshot predates the panel (emitting it again stores the panel). A line the reader would
skip (named by file and line), a row naming another role, or a row `--record` refuses exits 1 and
records nothing; the payload and the round written are `--record`'s. Rows keep panel order: the
merge's clustering and severity sort are not applied, and the epic contract asks for no `class`,
without which a row never clusters. `--discard` removes exactly the files the old panel
named, so a new emission never records rows written against old prompts. `--record <file>` stays
for hand-made rows and stamps nothing. The `tp run` driver records no epic round today; when it
gains epic units, their record command is `--record-inbox`, not a second merge.

### Batch review and the class report (v1.7.0)

`--milestones <m,m,...>` and `--all` exclude each other, every one-slice flag (`--milestone`,
`--epic`, `--epics`, `--name`) and the writes kept one slice at a time (`--record`, `--record-inbox`, `--resolve`,
`--resolve-all`, `--force`, `--discard`, `--grant-round`); each such call exits 2 and writes nothing. A milestone
listed twice is one slice.

| Call | Reads | Payload |
|------|-------|---------|
| emission | each listed milestone; `--all`: every milestone the tracks hold, in track order | `{slices: [{key, <emission>...}...], skipped: [{key, reason}]}` |
| `--status [--check]` | each listed milestone; `--all`: every slice directory, in track order | `{slices: [{key, round, state, stale_units, purpose_stale_units, open, open_by_role, grantable, max_rounds, grants_spent, next_action}]}` |
| `--report` | each listed milestone; `--all`: every slice directory, in track order | `{classes: [{class, epics, slices: [{key, rounds}]}]}` |

`--milestones` keeps the order given. Under `--all`, track order lists each milestone slice where
the graph's `milestones` tracks list its milestone, then every other slice — an `--epic` or
`--epics` slice, a milestone no track holds, a directory with no key — in slice directory name
order; a report's `slices` follow the same order.

`key` is the slice's key as `key.json` records it, `null` for a directory that records none and
whose rounds name none. An emission's entries are each slice's one-slice emission, `--role`
applied to each, led by its `key`, the one `--status --all` prints for that slice. The graph, the
policy and the role corpus are read once and every slice is prepared before any slice writes
state, so an unknown `--role` exits 2 with no slice written. A
slice that cannot emit is listed under `skipped`, in the order met, and the rest still emit: done
(`reason` names `done_by`), at its cap (the one-slice refusal's message and hint), failing to
prepare (a milestone no track lists, an unreadable round, a refusal such as open rows on a unit the
slice no longer reads or holds, message and hint), an unrecorded emission that changed (`reason`
`emission-changed`, with the change list and the slice's `--discard`; a batch never discards), or failing to write its
state.

A `--status` row is the one-slice `--status` cut to those keys, `state` one of `tp epic export`'s
loop states (`none`, `open`, `in_flight`, `stale`, `cap_reached`, `done`). A slice whose key is
unknown or names what the graph no longer holds gets a row graded without its staleness and a
`next_action` saying nothing runs on it; when such a slice is done, `next_action` reads
`legacy slice, done; no action (safe to delete <state dir>)`. `--check` exits 0 only when every
slice's own `--status --check` would — its loop done and every mechanical check passing — except
that such a row counts as done when its slice is done (a legacy slice needs no action); one that is
not done fails it, as its own `--status` exits 4; else exit 1. A round file tp cannot read exits 3.

`--report` reads the recorded `round-<N>.ndjson` files and writes nothing. A class is a row's
`class`; a row without one counts in no class. `epics` lists, sorted, the distinct epics the class's
rows name by `location` (`epic:<id>`; a `gate:<m>` row names none), so an epic two overlapping
slices raised it on is one epic; `slices` lists each slice that raised it with its rounds,
ascending. Classes sort by the number of distinct epics, descending, then by name. It carries no
`mechanize_candidates`: no registered check retires an epic review class, and a lint rule or a
`direct` tag check is the operator's. Without `--all` or `--milestones`, or beside `--status`,
`--check` or `--role`, it exits 2; a round file tp cannot read exits 3.

### Graph history (`--history`, v1.8.0)

`tp epic review <slice> --history` reads the slice's recorded rounds and the graph and writes nothing:
`{state_dir, rounds, current}`. Each recorded round is `{round, findings_by_role, diff_from, diff}`:
`findings_by_role` counts the round's findings by role, a finding naming none under `unattributed`;
`diff` is the difference from round `diff_from`, the round before, and both are `null` on round 1.
`current` is `{from_round, diff}`, the difference from the last recorded round to the slice's units as
the graph renders them now. `--from <a> --to <b>` holds rounds `a` and `b` only, `b` diffed from `a`,
and no `current`.

A difference is `{units_added, units_removed, units_changed, edges_added, edges_removed,
whys_changed, fields_changed, hashes_only, unchanged}`, each list sorted by unit key and never null:
an edge `{unit, to, why}`, a why change `{unit, to, before, after}` with both texts, a field change
`{unit, field, before, after}`. A round snapshotted before blocks were kept holds only hashes:
`hashes_only` is true, the edge, why and field lists are empty, and the unit lists stay known.
`unchanged` names the units under the same hash; `--compact` drops it and keeps every change.

`tp epic review --history --of-epic <id>` takes no slice: `{epic, slices, message?}`, each slice
`{state_dir, key, rounds}` whose recorded rounds' snapshots hold `epic:<id>`, each round `{round,
edges: [{to, why}], hashes_only}`, the edges in block order. An epic no recorded round holds prints
`slices: []` and a `message` saying it has no graph history, at exit 0; an epic the graph no longer
holds is still looked up, since history outlives it.

### Binding and status (v1.5.0)

A task file names its epic in the top-level `epic` (schema above). An epic's bound files are every
tracked or untracked `*.tasks.json` under the repository root, ignore rules respected, whose `epic`
names it. Status is derived on every read and never stored:

| status | holds when |
|---|---|
| `planned` | no bound file, no done record, no claim |
| `claimed` | no bound file, no done record, a claim |
| `specced` | a bound file, and no task of any bound file is `wip` or `done` |
| `in_progress` | a task of a bound file is `wip` or `done`, and not every bound file is at `release` |
| `done` | every bound file is at `release`, or, with no bound file, a done record |

`release` is the phase `tp resume` reports for the file, so a bound spec edited after its release
falls back to `audit` and its epic to `in_progress`. A claim on an epic with a bound file is
ignored; it outlives the binding, and `claim --release` still removes it. `done_at` is the done
record's `at`, else the `recorded_at` of the audit round that most recently brought the last bound
file to `release`; it is `null` when the epic is not done or that round carries no `recorded_at`.

### Gates, conditions and the epic block (v1.5.0)

A gate's members are its listed `members`, or, when it lists none or `gates` has no entry for the
milestone, every epic of the milestone that is neither a condition nor `deferrable`; `deferrable`
epics never hold it. Every milestone therefore has a gate.
A gate whose effective members are empty and that has no `threshold` is green, so a milestone holding
only conditions never holds back what opens after it; a trigger belongs inside the milestone it
gates (SKILL, Workflow E, Conditions).

- **Green**: every member `done` and, when the gate has a `threshold`, a `met` record. Members are
  read live, so one that falls back turns the gate red while `met` stands. `--met` copies the
  threshold into the record; a second `--met` overwrites it. A threshold edited after its record
  adds `threshold_changed: true` to `tp epic gate` and `tp epic status`, and the gate stays green.
- **Open** (v1.6.0): every milestone it opens after is open and has a green gate. A milestone opens
  after its `opens_after` entry, else the previous milestone of its track; a track's first milestone
  without an entry opens after none and is always open, as is one whose entry is `[]`. A milestone
  on an `opens_after` cycle, or opening after a name no track lists, is closed (both lint errors); a
  milestone two tracks name takes its first place. Only an open milestone's epics are ready; a
  closed milestone never holds a bound file back.
- **Conditions**: an epic with `condition: true` has no bound file and no claim, and is done only by
  `tp epic done <id> --evidence`, which also records an unbound work epic done.

The epic block reads direct dependencies only: an epic's own `depends_on`, a done record counting as
done whatever lies behind it. An any-of group is satisfied once one member is done by the same rule
(v1.7.0). While one of a bound file's epic's dependencies is not `done`, or one of its groups is not
satisfied:

| command | behaviour |
|---|---|
| `tp next`, `tp next --peek` | `{done: false, message, blocked_by_epics}`, exit 4; a `wip` task is still returned. When every blocker is a condition, which only the operator decides, it adds `operator: {decision: "epic-done", commands: ["tp epic done <c> --evidence <evidence>"]}` (v1.6.0) |
| `tp ready` | `{ready: [], blocked_by_epics}` in every mode, `--count` and `--ids` too; `--first` exits 4 |
| `tp claim` | exit 1, the error object carrying `blocked_by_epics`, when an id it was given is an `open` task (`--all-ready`: when the file holds one); ids none of which is `open` answer as on an unbound file — not open, not found, exit 4 |
| `tp done` | refuses a task that is not `wip`: by id at exit 1, by several ids and by `--batch` as a failed row carrying `blocked_by_epics`, exit 1 when the block refuses every row; a `wip` task closes, and the next-task counts leave blocked tasks out. The block is judged on the file read under the lock, after the quality gate ran |
| `tp commit` | its implicit claim would start an `open` task, so it exits 1 with `blocked_by_epics`, staging and writing nothing; a `wip` task commits |
| `tp resume` | with no `wip` task, the `epic-blocked` blocker and no implement unit |

`blocked_by_epics` lists the plain dependencies not done (`[]` when only groups block). Every payload
above that carries it adds `blocked_by_any_of` while a group is unsatisfied, one list of member ids
per group in `depends_on` order, and the message names each group `one of {A, B}`, as in `epic w is
blocked by c, one of {a, b}` (v1.7.0). The operator action exists when every plain blocker is a
condition and every group has a condition member whose milestone is open and whose own dependencies
are done, the members the operator can record now; it adds `choices: [["tp epic done <a> --evidence
<evidence>", ...]]`, one list per group of those members' records, any one of which satisfies it
(`commands` is then `[]` when no plain condition blocks).

A file with no `open` task has nothing to start, so `tp next`, `tp ready` and `tp claim` answer it as
they answer an unbound file (`tp claim` exits 4) and carry no `blocked_by_epics`. A `*.tasks.json`
under the repository that cannot be parsed may be bound to any epic, so every command that derives
an epic's status or looks up its bound files exits 3 naming it rather than guess.

A file holding no task at all has no tasks yet, not all of them complete (v1.6.0). `tp next` and
`tp next --peek`, with or without `--epic`, `tp brief` with no id and `tp plan` answer
`{done: false, message, phase, hint, command}` and
exit 4, as their other no-task answers: `phase` is the one `tp resume` reports for the file (`review`
or `decompose`), `hint` its next step and `command` that step's tp command, absent when it has none.
`tp ready --first` and `tp claim --all-ready` exit 4 with the same message and hint, and `tp ready`'s
other modes keep their empty answer and say it on stderr.

A file bound to an epic the graph does not hold, or with no graph file, behaves as unbound, and
`tp next`, `tp ready`, `tp claim` and `tp resume` say so on stderr.

### Read payloads and `tp epic export` (v1.5.0)

The read commands write nothing and list epics in graph order, every list `[]` when empty.

- **`downstream`** (v1.6.0): `{longest_chain, dependents, dependents_open, dependents_by_milestone:
  [{milestone, dependents}]}` over the not-done epics depending on an epic, transitively, itself
  excluded. A done epic cuts every path through it; a condition is traversed but never counted.
  `longest_chain` is the most such epics on one path, `dependents` their count, `dependents_open`
  those in an open milestone (every open track head included). `dependents_by_milestone` lists
  milestones with at least one, tracks in graph order, each in track order, then untracked ones.
  On a dependency cycle (a lint error) its members depend on each other: each counts the others,
  and they share one chain, whatever the order of the epics. v1.7.0: while an any-of group is
  unsatisfied, each member reaches the group's epic and what depends on it; once one member is
  done, the others no longer do. A moot epic counts in no downstream and has none of its own.
  `dependents` counts an epic once however many members or groups lead to it, so summing the
  downstreams of a group's members double-counts by design. `--compact` leaves
  `dependents_by_milestone` out of every ready item, on `tp epic ready` and `tp epic status`.
- **`actionable`** (v1.6.0): a condition is actionable when it is not done, every direct
  dependency is done, its milestone is open, and at least one of: it is a member of an open
  milestone's gate (explicit `members`, since the default members leave conditions out), so
  deciding it can turn that gate green; nothing depends on it; or some not-done dependent, in an
  open milestone or with a bound file, has only conditions among its undone direct dependencies.
  The first keeps a condition that holds a gate from waiting on a dependent in the milestone that
  gate opens, which would never open. v1.7.0: an epic depends on a condition through a plain edge
  or an any-of group naming it; an unsatisfied group counts as a condition when one of its
  condition members has its milestone open and its own dependencies done, and once a group is
  satisfied its epic leaves the other members' actionability.
- **`not_actionable`** (v1.6.0): on every undone condition that is not actionable, every reason that
  holds, in this order: `milestone` (its milestone is not open), `dependencies` (a direct dependency
  of its own is not done), `live_held` (v1.38.0: a direct dependency, or since v1.39.0 a member of a
  gate naming the condition in `live_holds_on`, has a `live_after` target not done, so `tp epic done`
  would refuse the condition), `dependents` (no open milestone's gate holds it and no dependent that can
  move waits on it and on conditions alone; v1.8.0: a dependent `deferrable` in its milestone's gate
  does not count), `deferrable` (v1.8.0: its own milestone's gate lists it `deferrable`). Absent on
  an actionable condition; a condition never carries `waiting_on`, which is a milestone's key.
- **moot** (v1.7.0): an undone epic is moot when no gate holds it (a member of any milestone's
  gate), at least one `depends_on` entry names it, every any-of group naming it is satisfied, and
  every plain edge naming it comes from a moot epic, so what only a lost alternative needed is moot
  too. It is derived on every read: a new plain edge from an epic that is not moot makes it count
  again. A moot epic is in neither `ready`, `claimed` nor `operator.conditions`, `--all` included,
  and in `tp epic status`'s `blocked` a moot condition carries `moot: true` in place of
  `not_actionable`. An epic a gate holds is never moot: it stays the operator's to defer or remove.
  A gate member's `live_after` targets count as held by its gate (v1.38.0).
- **`tp epic ready [--all]`**: `{ready: [{id, title, milestone, downstream}], claimed: [{id, title,
  milestone, by, at}], operator: {conditions: [{id, title, milestone, actionable, not_actionable?}],
  gates: [{milestone, threshold}], threshold_rewrites: [{milestone, threshold, command}]}}`. `ready` is sorted by `longest_chain`, then `dependents`, both
  descending, then graph order; `claimed` holds the epics that would be ready but for their claim, in
  graph order; a bound epic is in no list. A work epic is a candidate when every direct dependency
  is done and every any-of group has a done member (v1.7.0). `operator.conditions` holds the
  actionable conditions; `--all` lists every not-done condition of a tracked milestone that is not
  moot with `actionable` `true` or `false`, and `not_actionable` on each `false` one.
  `operator.gates` names gates whose members are done and whose threshold is written, not a
  placeholder, and has no `met`, open or not, in track order. `operator.threshold_rewrites`
  (v1.8.0) lists each gate with no `met` whose threshold is a placeholder, done members or not,
  once, in track order: `{milestone, threshold, command}`, `command` reading
  `tp epic set gates.<m>.threshold=<threshold>`. `tp epic status` and `tp epic export` carry both
  lists per milestone. `--all` lifts the open-milestone rule.
- **`tp epic gate <m>`**: `{milestone, green, members: [{id, state, status}], deferrable: [{id,
  status}], threshold?, met?, threshold_changed?}`, `state` `green` or `red`.
- **`tp epic scope <m>`**: `{fingerprint, milestone, purpose, members, members_implicit,
  member_count, closure: [{milestone, track_index?, cross_track?, size, epics: [{id, any_of?,
  deferrable?}]}], shrink: [{epic, member, any_of?, size, leaves}], outside: [{id, deferrable?,
  condition?, no_dependents?}], deferrable_in_closure, holds_opening: [{milestone, members_implicit, size, epics}],
  critical_path: {by_count, by_estimate: {chain, estimate_minutes}}}`. `purpose` is the gate's
  `purpose` trimmed, `null` when it is unset, empty or only whitespace. `members` is `GateMembers`'
  list, `members_implicit` true when the gate names none, `member_count` its length. `closure` is the
  not-done epics the not-done members reach through `depends_on` entries not yet satisfied, members
  included, and (v1.38.0) every member's not-done `live_after` targets with what they reach, a done
  member's too, cut at done epics and never entering a moot one, per milestone in milestone order;
  `track_index` is the index of the milestone's track in `milestones`, absent for a milestone no track lists, and
  `cross_track` marks every milestone other than `<m>` that shares no track with it (two untracked
  milestones share none), as information.
  The *required* part is what the members reach through plain edges alone and carries no `any_of`;
  every other closure epic is optional and its `any_of` is the group of the alternative it hangs
  from: the unsatisfied group that reached it, or the mark of the epic whose plain edge did, the
  first in walk order when two groups reach it. `deferrable: true` marks a closure epic the gate
  lists `deferrable`, required or optional. `shrink` holds, for each closure epic that takes
  another with it, the epics that leave: for a non-member, when every edge into it is cut; for a
  member (`member: true`), when it is dropped from the gate; `any_of` is the epic's closure mark.
  `size` counts the epic itself, `leaves` is sorted, rows go by size descending, then id; the rows
  cost one closure walk per closure epic. `outside` is the milestone's not-done epics the closure
  misses, moot ones left out, in graph order, under implicit members too (they leave deferrable and
  condition epics out); `no_dependents: true` marks one no `depends_on` entry of the graph names,
  plain or as an any-of member. `deferrable_in_closure` is the gate's `deferrable` epics in the
  required part, which cannot actually be deferred (no lint rule reports this); `[]` when none.
  `holds_opening`: for each gate `<m>` opens after directly (its effective `opens_after`, not their
  predecessors in turn), in that order, the gate's not-done effective members `<m>`'s closure does not
  contain, sorted, with their count as `size` and `members_implicit` saying whether that gate names
  no members; a gate with none is left out. They hold `<m>`'s opening for nothing, and are not epics
  to delete; a deferrable is no member, so it is never listed. The lever depends on the
  predecessor's gate: under an implicit one, make the epic deferrable there; under an explicit one
  the only structural move is removing the epic from that gate's `members` (it cannot be both member
  and deferrable), a decision about the predecessor that its own scope unit asks, not `<m>`'s. What
  other gates need is no input, so a row for a product milestone that follows another can
  legitimately be long.
  `critical_path` is `tp epic status`'s `milestones[m].critical_path`.
  `fingerprint` is the hex sha256 of the sorted members, the sorted ids of the closure drawn blind to
  status (every epic taken as not done, every any-of member followed), the threshold, the sorted
  deferrables and the purpose, each part labelled and length-prefixed, an unset purpose adding no
  part: closing an epic, satisfying a group or reordering the members or the deferrables leaves it;
  a rewritten threshold or purpose, a changed deferrable list or a change in the epics the members
  reach moves it. `--compact` prints a strict subset of the same keys, the fingerprint still first:
  `{fingerprint, milestone, purpose, members?, members_implicit, member_count, closure: [{milestone,
  track_index?, cross_track?, size}], shrink: [{epic, member, any_of?, size}],
  deferrable_in_closure?, holds_opening: [{milestone, members_implicit, size}], critical_path: {by_count}}`; it drops an
  implicit gate's `members` list, the closure's epic lists, each shrink row's `leaves`, `outside`,
  each holds_opening row's `epics`, an empty `deferrable_in_closure` and `by_estimate`. It writes
  nothing and runs under `TP_UNATTENDED`.
- **`tp epic status [--milestone <m>] [--open]`**: `{critical_path: {by_count}, milestones: [...]}`.
  The top-level `by_count` is the longest chain of not-done epics in the whole graph, in work order,
  counted in work epics; ties go to the chain ending earlier in graph order; v1.7.0: at an
  unsatisfied any-of group it goes through the member with the shortest remaining chain, the first
  listed on a tie, and a moot epic is on no chain; it never ends at an epic `deferrable` in its
  milestone's gate, though it goes through one a later epic of the chain depends on; it ignores
  `--milestone`, `--open` and `--compact`. Each tracked milestone once, in track order:
  `{milestone, open, opens_after, waiting_on, counts: {planned, claimed, specced, in_progress, done,
  conditions_done},
  share_done, gate, ready, claimed, blocked: [{id, title, milestone, held_by, blocked_by,
  held_by_any_of, blocked_by_any_of, not_actionable?, moot?}], operator,
  critical_path: {by_count, by_estimate: {chain, estimate_minutes}}, throughput: [{week, done}],
  rollup: [{epic, estimate_minutes, actual_minutes, tracked, estimate_total}]}`. `opens_after` is
  the effective list, defaults applied; `waiting_on` those of it not open or not green, `[]` once
  open. `--open` keeps the open milestones only; with a `--milestone` that is closed it exits 4
  naming what the milestone waits on. `gate` is `tp epic gate`'s payload; `ready` and
  `operator` are `tp epic ready`'s, filtered to the milestone; `claimed` is every epic whose status
  is `claimed`, blocked ones too. The status counts and `share_done` cover work epics only:
  `share_done` is `done` over the milestone's work epics to two places, 0 with none, and a done
  condition counts in `conditions_done` alone. `blocked` is each not-done epic with a dependency not
  done, less the epics `deferrable` in the milestone's gate (v1.8.0; export's own `epics[]` item
  for one still says `blocked` and `blocked_by`): `blocked_by` every such dependency once,
  `held_by` the conditions among them (v1.6.0), as export's epics, `blocked_by_any_of` and
  `held_by_any_of` the export's group lists (v1.7.0), and
  on a condition `not_actionable`, or `moot: true` on a moot one (v1.7.0). `by_count` runs in work
  order, the gate member last, `[]` when every member is done; ties go to the earlier gate member,
  then the earlier dependency; at an unsatisfied any-of group the chain goes through the member with
  the shortest remaining chain, `by_estimate` the lightest, the first listed on a tie (v1.7.0).
  epic on a chain has no estimate. `throughput` lists only weeks with a done work epic, ascending, as
  UTC ISO weeks (`2026-W45`), counting epics `done` now. `rollup` has a row per bound epic, summing
  `tp report`'s totals over its files; `estimate_total` sums every task's estimate whatever its
  status, the other figures closed tasks only. `--compact` leaves each milestone's `critical_path`
  (v1.6.0: the top-level one carries the chain), `throughput` and `rollup` out. So
  `--milestone <m> --compact` prints one `critical_path`, the top-level one, which is the whole
  graph's chain and not `<m>`'s: read a milestone's own chain without `--compact`.
- **`tp epic export`**: JSON, `{version, generated_at, critical_path, graph, milestones, epics, slices, lint}`, every key
  always present; `critical_path` is `tp epic status`'s top-level one (v1.6.0); `--md` prints the
  per-milestone tables instead, a group as `one of {A, B}: <why>`, and `--compact` is ignored.
  `version` is 2 (v1.7.0, since a `depends_on` entry may carry `any_of` in place of `id`; 1
  before); renaming, removing or retyping a key bumps it, adding one does not. The graph file keeps
  its own `version: 1`.
  - `graph` is `.tp/epics.json` as stored, each epic's `description` included (v1.11.0, additive,
    so the export keeps its version); `milestones` is `tp epic status`'s `milestones`,
    uncompacted.
  - `epics`: `{id, title, milestone, condition, status, done_at, files, downstream?, actionable?,
    not_actionable?, moot?, held_by, blocked_by, held_by_any_of, blocked_by_any_of, blocked,
    held}`, `done_at` RFC 3339 or `null`. `downstream` is the one above without
    `dependents_by_milestone`, absent on a done or moot epic; `actionable` is present on conditions
    only, `false` once done; `not_actionable` on an undone condition that is not actionable;
    `moot: true` on a moot epic, in place of both (v1.7.0). `blocked_by` lists the undone plain
    dependencies, `held_by` the conditions among them, both epic ids in `depends_on` order;
    `blocked_by_any_of` holds one member list per unsatisfied any-of group, `held_by_any_of` those
    whose every member is a condition (v1.7.0); `blocked` and `held` say whether a list of their
    kind is not empty, so no reader combines them. `files` is `[]` when unbound, else each `{path,
    phase, tasks: {open, wip, done}, review, audit, ground}`: `path` relative to the git toplevel,
    `phase` `tp resume`'s, each loop `{round, state}`. Review and audit count recorded rounds, `state`
    `none`, `done`, `stale` (review only), `cap_reached` or `open`; ground counts emitted rounds,
    `state` `none`, `complete` or `open`.
  - `slices`: each `.tp/epic-review/` directory in name order, `{dir, key, round, state, grantable,
    max_rounds, grants_spent, stale_units, purpose_stale_units, open_by_role}`, the last four as `--status` prints them
    (v1.8.0) and no per-round history, which is `--history`'s. `key` is
    its `key.json` record; without one, the key whose hash equals the directory name among the
    units its recorded rounds name (read-only, nothing is written), else `null`; `state` is `done`,
    `in_flight` (emitted, not recorded), `none`, `stale`, `cap_reached` or `open`, graded as
    `tp epic review --status` does, `grantable` too (v1.7.0). A null-key slice, or one naming an
    epic or milestone the graph no longer holds, is graded without staleness, so it is never
    grantable and its `stale_units` is `[]`.
  - `generated_at` (v1.8.0): the RFC 3339 UTC time of the derivation, right after `version`; two
    exports of an unchanged repository differ in it alone.
  - `lint` (v1.8.0): `{errors, warnings, info}`, the counts `tp epic lint` reports for the same
    file under the same placeholder pattern; it survives `--compact`.
  - `milestones[].state` (v1.8.0): `{members_done, members, threshold}` — the gate's members done
    of its members, `deferrable` epics in neither count, and `threshold` one of `met` (a met record,
    whatever the text), `absent` (empty or blank), `placeholder` (the pattern matches) or `written`.
    Each milestone's `operator` carries `threshold_rewrites` as `tp epic status` does.
  - `epics[].layout` (v1.8.0): `{lane, lane_kind, column, row}`, the epic's place on the dashboard's
    map, derived from the graph alone and the same on every export of one graph. Milestones whose
    `opens_after` entry is an explicit `[]` form the `triggered` lane; over the rest, the longest
    opening chain is the `main` lane and the remaining milestones are taken longest chain first into
    `parallel` lanes, emitted in graph-file order of their first milestone. `lane` is the index in
    the order main, parallel lanes, triggered; `column` is the milestone's opening depth over the
    effective `opens_after`; `row` the epic's place inside its milestone, epics ordered by the mean
    row of their dependencies in milestones already placed, an epic with no dependency just before
    its first dependent, ties in graph-file order. Absent on an epic whose milestone no track lists.
    A cycle's closing edge is ignored, so a graph lint refuses still lays out.
  - bound files (v1.8.0) add `bound_at` and `imported_at` when the task file carries them, each
    omitted otherwise.

### `--epic` on `tp resume`, `tp next`, `tp ready` (v1.6.0)

`--epic <id>` names the task file as `--file` would, overriding `TP_FILE`: the epic's only bound
file, else the only one whose phase is not `release`. Otherwise it exits 4: naming the candidates
(the files not at `release`, or every bound file when all are) in the message and as a `candidates`
array of `--file` arguments; saying the epic has no bound task file; or, for an id the graph does
not hold (or with no graph file), `epic "<id>" is not in the graph`. With `--file` it exits 2; an
unreadable task file exits 3. A task file's path, here and in every write payload's `file`, is
relative to the directory the command ran in, symlinks resolved on both sides, so it works as
`--file` from there, a subdirectory or a symlinked cwd (macOS `/tmp`, `/var`) included.

### Exit codes (`tp epic`)

| code | outcome |
|------|---------|
| 0 | the command completed; for `tp epic lint`, no error-severity finding; for `--status --check`, the loop is `done` and every mechanical check passes, with `--milestones`/`--all` on every slice; for `tp epic gate`, the gate is green; `done --undo` with no record and `claim --release` with no claim change nothing |
| 1 | `tp epic lint` found an error; a write whose after-state adds a lint error (never `tp epic done` or its `--undo`: the operator's record is written, and the lint reports what it adds), a `tp epic apply` payload included; `tp epic remove` of an epic another depends on, through an edge or a group membership, without `--force`, or of a `tag_checks` provider even with it; `tp epic rename` to an empty id, the same id or an existing epic's; `tp epic import` over a file holding epics without `--force`; a `--record` row missing a required key or locating outside the slice (the whole file is refused); a `--record-inbox` file holding a line the reader skips (named by file and line) or a row naming another role than its file's, or a row `--record` refuses; `--status --check` not done (with `--milestones`/`--all`, any slice not done or not held by the graph); `--resolve` of an already resolved finding without `--force`; `milestone add` of a name a track already holds; `tp epic gate` of a red gate; `tp epic claim` while a claim exists (the message names its holder), or of a condition, a done epic or one with a bound file; `tp epic done` of an epic with a bound file, or of a condition with an empty acceptance; `gate --met` while a member is not done or the threshold is empty; `set <id> condition=true` on an epic with a bound file or a claim; outside `tp epic`, `tp init --epic` and `tp set --epic` naming an epic the graph does not hold, a condition or a done epic (nothing is written), and `tp import` of a document naming an epic other than the one the task file is bound to (nothing is written; re-bind with `tp set --epic`) |
| 2 | usage: a payload key outside the schema, an unknown `set` field or gate field (`gates.<m>.<field>=`) or bad JSON, an `opens_after=` value that is not an object of string lists (a `null` list included, on `set` and `import` alike), an `add` or `--bulk` payload that names `claimed` or `done` and a `set gates=` one that names `met`, a malformed `tp epic apply` row, an unknown `op` or an `add` row of an id an earlier row removes, a `condition=` value other than `true`/`false`, `review` without exactly one of `--milestone`/`--epic`/`--epics`, `--name` without `--epics` or an empty `--epics`, `milestone add` without exactly one of `--after`/`--before`/`--new-track`, an unknown `--role`, an invalid `--resolve` status, an out-of-range or repeated index or a `wontfix`/`duplicate` without evidence, `tp epic done` without exactly one of `--evidence`/`--undo`, `gate --met` without `--evidence` or `--evidence` without `--met`, `claim --release` with `--by`, `--grant-round` beside another mode or a batch flag, `--milestones` beside `--all`, either beside `--milestone`/`--epic`/`--epics`/`--name`/`--record`/`--record-inbox`/`--resolve`/`--resolve-all`/`--force`/`--discard`, `--record-inbox` beside `--record`, `--discard` beside `--record`/`--record-inbox`/`--resolve`/`--resolve-all`/`--status`/`--check`/`--history`/`--of-epic`/`--report`/`--grant-round`/`--role`/`--force`, `--force` without `--resolve`/`--resolve-all`, a `--milestones` list that is empty or holds an empty name, `--report` without `--all` or `--milestones` or beside `--status`/`--check`/`--role`; and under `TP_UNATTENDED` every writer, `--record`, `--record-inbox`, `--discard` (escalate `discard-emission`), `--grant-round` (escalate `grant-round`), `tp epic done` and its `--undo`, `gate --met`, and `tp init --epic`, `tp set --epic` (an empty value too) and `tp epic rename` (escalate `epic-binding`) — `tp epic claim` runs |
| 3 | file: no graph file, a malformed one, unreadable slice state, or `--resolve` with no recorded round; a re-emission of an unrecorded round whose emission changed; an empty `--record` file over a round whose emission named role files; `--resolve`/`--resolve-all` while the next round is emitted and unrecorded (dispositions are frozen); `--record-inbox` with a role's file missing, no emission, or a snapshot from before v1.10.0; for `tp epic review` and `tp epic export`, a `.tp/config.json` that is not valid JSON (`lint`, `ready` and `status` warn instead and use the default placeholder pattern, and an invalid `epic.threshold_placeholder` exits no command 3); for `ready`, `status`, `gate`, `scope` and `export`, no graph file or an unreadable bound task file |
| 4 | state: an absent epic (`set`, `remove`, `rename`'s `<old>`, `link`/`unlink`'s `<from>`, the subject of a `tp epic apply` row at that row, `review --epic`/`--epics`, `claim`, `done`), edge (`unlink`, an `apply` unlink row), any-of group (`unlink --any-of`) or milestone (`review --milestone`, `milestone add`'s anchor, `gate`'s milestone, `scope`'s milestone, `status --milestone`, `set gates.<m>.<field>=`, the message listing the milestones the tracks hold), or a `status --open --milestone` that is closed; a stale `--if-revision`; a reached cap — `review_max_rounds` rounds recorded and not converged — refuses emission and `--record`, naming the slice's `--resolve` and the key that raises the cap (on a stale slice, `--grant-round` first); `--grant-round` on a slice below its cap, unchanged since its last round, done, or with a grant open; an emission whose last recorded round left a row with no resolution on a unit the slice no longer holds or no role reads; `--discard` with no unrecorded emission |

`--history` (v1.8.0) adds to the table: 2 for `--from` or `--to` without the other or without
`--history`, and for `--of-epic` beside a slice flag, `--from`/`--to` or any other flag of the command,
or without `--history`; 3 for a slice with no state directory; 4 for a `--from`/`--to` round the slice
did not record. It runs under `TP_UNATTENDED`: it writes nothing.

`tp epic layout` (v1.28.0) exits as `/api/layout` answers (**Layout** below): 2 for a `--view`
outside the set, a flag the view does not take, a scope without `--milestone` or a neighbourhood
without `--epic`, a `--depth` that is not an integer or a `--pack` other than `rows` or `tree`; 3
with no graph file or an unreadable bound task file; 4 for a milestone no track lists or an epic
the graph does not hold. It writes nothing and runs under `TP_UNATTENDED`.

## Task Export and the Dashboard (v1.8.0)

### The task file's two times

| Key | Shape | Written by |
|-----|-------|------------|
| `bound_at` | RFC 3339 UTC, top-level, omitted when unset | `tp set --epic <id>` and `tp init --epic <id>` when the binding changes: re-binding the same epic keeps it, binding another moves it, and `tp set --epic ""` removes it with `epic`. `tp import` keeps it as it keeps `epic` |
| `imported_at` | RFC 3339 UTC, top-level, omitted when unset | every `tp import` into the file, `--force` included; no other write touches it |

A file written before v1.8.0 has neither key, loads, and saves without gaining them; nothing reports a
time for it. `tp epic export` copies both onto the bound file's entry and `tp export` prints both
(`null` when absent).

### `tp export` (version 1)

The read model of one task file, the one `--file` names or discovery finds; it takes no positional and
writes nothing.

```
{version: 1, path, spec, epic, bound_at, imported_at, sections, tasks, loops, resume}
```

- `path` is the task file and `spec` its spec, repo-relative; `epic`, `bound_at` and `imported_at` are
  `null` on a file without them.
- `sections`: `[{anchor, heading, line, paragraphs: [{anchor, line, text}]}]`. `§0` is the preamble
  (left out when empty); a numbered heading of level 2 to 6 opens `§<number>`; an unnumbered level-2
  heading opens `§<slug>` (lowercased, each run of characters other than letters and digits one
  hyphen), a repeated slug taking the next free suffix (`-2`, `-3`); a level-3-or-deeper unnumbered
  heading is a paragraph of its section. A paragraph is a run of non-blank lines, a fenced block one
  paragraph, anchored `§N ¶M`; frontmatter is no paragraph but counts in `line`. An anchor depends only
  on the text above it, so an edit leaves every earlier anchor unchanged.
- `tasks`: each task as stored plus `state` — `ready`, `waits_on_task`, `waits_on_epic`, `held`
  (v1.29.0: `waiting` set while open, its dependencies done and its epic not blocking), or its
  `wip`/`done` status — and `waits_on`, its undone dependencies, or, under the epic block, the epic's
  undone dependencies, a group written `one of {A, B}`.
- `loops.{ground, review, audit}`: each `{cap, clean_rounds_needed, streak, rounds}`; `cap` is `null`
  uncapped and on ground; ground's `clean_rounds_needed` is 1, since its `--check` reads the latest
  round. The review and audit loops add `carried_blocking` (v1.16.0; audit v1.18.0), the count of
  carried blocking rows that hold the loop open whatever `streak` says, absent at 0 (Review
  convergence, Audit convergence). Each recorded round is
  `{round, recorded_at, findings, clean, snapshot_diff}` (ground: `fails`,
  its `FAIL` rows, in place of `findings`); a ground round stores no time, so its `recorded_at` is the
  round file's modification time. `snapshot_diff` is `{changed, removed}` against the round before's
  snapshot of the same phase, `null` on round 1 or when a snapshot is missing. A review round also
  carries `finding_rows`, its round file's findings `[{severity, role, class, location, finding,
  disposition}]` (`role`, `class` and `disposition` left out when the row has none), absent when the
  round holds none or its file cannot be read.
- `resume` is `tp resume`'s payload for the file, exactly as that command prints it.

`--compact` keeps each section's `anchor`, `heading` and `line` and drops its `paragraphs`, drops each
task's `description`, sets every `snapshot_diff` to `null`, drops every `finding_rows`, and compacts `resume` as
`tp resume --compact` does.

### `tp export --list` (version 1)

```
{version: 1, files: [{path, title, epic?, epic_state?, phase, tasks: {open, wip, done},
                      review: {round, state}, audit: {round, state}, next_step, escalations?,
                      content_hash, updated_at?}]}
```

One row per `*.tasks.json` git sees, tracked or untracked and not ignored, bound or not; outside a
git repository `files` is `[]`. `title` is the spec's first heading; `epic_state` the epic's
derived status (`null` with no graph); `phase` and `next_step` what `tp resume <file>` reports;
`review`/`audit` `{round, state}` as `tp epic export`'s bound files carry them; `escalations` the file's
escalate blockers; `content_hash` the lowercase hex SHA-256 of the task file's bytes followed by its
spec's, which moves with an edit to the spec's text or a task's acceptance or description that no
other field shows; `updated_at` (v1.28.0) the RFC 3339 time the file was last worked on, the latest
of its tasks' `started_at` and `closed_at` and its `bound_at` and `imported_at`, or with none of
those the latest recorded review or audit round, never the file's mtime, which a checkout resets.
`epic`, `epic_state`, `escalations` and `updated_at` are omitted when empty. Rows run in phase
order (`review`, `decompose`, `implement`, `audit`, `release`), escalated rows first within a phase,
then by path. A file that cannot be read keeps a `{path, error}` row, sorted last, and the rest are
whole. `--list` ignores `--file` and `--compact`.

### `tp dashboard`

Serves the embedded page and its data on `127.0.0.1:<port>` (7377 unless `--port`), prints the URL —
the bare URL in a TTY, `{url}` when piped or under `--json` — and serves until `SIGINT` or `SIGTERM`.

**Another machine** (unreleased). `--listen <ip>` binds that address instead: `0.0.0.0` for every
interface, or one address such as a VPN's. `--allow-host <name>` (repeatable) adds a name the page
may be opened under. For example `tp dashboard --listen 0.0.0.0 --allow-host mini.local` answers at
`http://mini.local:7377/` as well as locally. Off loopback there is no password and no TLS: anyone who
can reach the address reads the specs, tasks and evidence, and stderr says so. Stdout then carries the
local URL first and one per allowed name (a TTY prints a line each; JSON adds `network_urls`).
`--allow-host` without `--listen` keeps the loopback bind, for a proxy in front of it. A `--listen`
that is not an IP address, or an `--allow-host` that is empty or carries a scheme, port or wildcard,
exits 2. A port something already answers on counts as taken, whichever address it was bound on.

When 7377 is taken and `--port` was not passed, it serves on a free port the system picks instead,
says so on stderr, and the printed URL names that port; a port named with `--port` is never swapped.
It writes nothing to the repository and loads nothing remote. The page's brand and tab title read
`tp <project> dashboard` (v1.21.2), `<project>` being the name of the repository root's directory, or
of the working directory outside git, so two dashboards open side by side tell apart.

| Request | Answer |
|---------|--------|
| a `Host` other than `127.0.0.1:<port>`, `localhost:<port>` or the `--listen` address with the port (name case-insensitive, port required), an `--allow-host` name (any port or none), or, off loopback, any IP address with the port | 403, before anything else |
| any method but `GET` | 405 with `Allow: GET` |
| `/`, `/style.css`, `/pure.js`, `/app.js`, `/graph.js`, `/favicon.svg`, `/i18n/en.json`, `/i18n/tr.json`, `/vendor/deckgl-9.3.12.min.js` | the page, `no-cache`, asking for its own files with `?v=<stamp>` (a stamped file is cached as immutable); the vendored renderer, the one file under `/vendor/`, with `Content-Encoding: gzip` when the request accepts it, decompressed otherwise |
| `/api/events` | the event stream below |
| `/api/export?file=<path>`, `<path>` a `tp export --list` row's `path` | `tp export --file <path>`'s JSON, uncompacted |
| `/api/history?milestone=<m>` (or `epic=`, `epics=`, with `name=`, and `from=`/`to=`) | that slice's `tp epic review --history` JSON |
| `/api/epic-history?epic=<id>` | `tp epic review --history --of-epic <id>`'s JSON |
| `/api/layout?view=<plan\|milestones\|scope\|neighbourhood\|tasks>[&pack=rows\|tree]` (v1.13.0, `plan` and `pack` v1.17.0, `tasks` unreleased) | one view of the graph laid out as a forest packed into columns (**Layout** below) |

A GET answer is byte-equal to the command's stdout. An error answers tp's `{error, code, hint}`:
HTTP 400 for code 2, 404 for codes 3 and 4. No response carries a CORS header.

`/api/export` takes no filesystem path from the request: `<path>` must be byte-equal to a `path` of
`tp export --list` as the server derives it at that request, and is then answered as
`tp export --file <path>` answers it run at the repository root, which the list's paths are
relative to: the file served is the listed one whatever directory the server started in, and the
payload is byte-equal to that command's from a subdirectory or a symlinked one too; an error carries
its code and hint, and its message names the file as that command does, except that a server
started below the root names a listed file it cannot read by its absolute path. Whether a path is
listed is decided from the paths alone, reading no other task file. Any other value (another
spelling of a listed file, such as `./`
or its absolute path, or none) answers 404 with code 4, the code of a named object that does not
exist, and a hint naming `tp export --list`. A listed task file whose `spec` names a file
elsewhere, or that is a symlink, is read exactly as `tp export` reads it.

**Events.** `/api/events` is a server-sent event stream. While at least one page listens, the server
derives three payloads in-process every 2 seconds, concurrently (v1.16.1), and pushes each, as one
line of JSON under its event name, only when it differs from the last push with a top-level
`generated_at` left out:

| Event | Payload |
|-------|---------|
| `epic-export` | `tp epic export`'s JSON, while a graph file exists |
| `export-list` | `tp export --list`'s JSON |
| `summary` | the summary below, over an empty graph when there is none |

A page that connects first receives the current state, in the order the table lists the payloads. A
derivation that fails is pushed under its event as tp's `{error, code, hint}`; the page shows it as a
banner over the last good payload, greyed. A page more than 32 events behind is dropped and
reconnects, and the loop stops when no page listens. A hidden tab closes its stream and opens a new
one when it is visible again, reading the current state afresh (v1.16.1), so hidden tabs hold none
of the browser's connections to the dashboard.

The epic drawer shows a selected epic's `description` (v1.11.0), read from the export's raw graph,
as markdown (v1.17.1): headings, lists, tables, fenced code, bold, italic, code spans and http(s)
links are drawn, and everything else, raw HTML and other link schemes included, is escaped text.

**Owners** (v1.23.0), read from the export's raw graph and drawn only when it declares `owners`;
without them the page is the one it was before. Every handle and display name is escaped text.
The drawer lists an epic's owners in order, by display name or handle. The graph card offers an
owner selector, which keeps one owner's epics, or the unowned ones, lit and dims the rest, and a
colour-by-owner switch: the fill is the epic's first owner's colour and the border keeps its state
mark, the legend showing the two under separate headings. A colour is taken by position in the
declared set from eight slots, defined for both themes; owners past the eighth share one "other"
swatch, unowned epics have their own, and an epic with more than one owner carries a `+N` mark.
Legend counts are by membership, never by paint. The operator view groups the conditions to decide
under "waiting on <owner>", a condition with two owners under each, so group counts can sum past
the conditions, whose distinct number heads the list; the unowned group comes last. An epic naming
only handles the set does not declare counts as unowned.

**Language** (v1.17.0). The page reads in English or Turkish: an EN | TR switch in its header
picks one, the browser keeps the choice, and without one a browser language starting `tr` reads
Turkish and any other English. The words come from `/i18n/<lang>.json`; every API answer and
event stays English and serves states as values (`claimed`, `cap_reached`, a phase name), which
the page words, so a payload carries no translated word and reads the same in both languages.

**Layout** (v1.13.0; the forest, `plan` and `pack` v1.17.0). `/api/layout` lays one view of the
graph out, so the page draws it and computes nothing about the graph. It is presentation, not a
versioned contract, and no command prints it. The query names one `view` of a closed set, each taking
only its own parameters, and every view takes an optional `pack=rows|tree` (default `rows`):

| Query | View |
|-------|------|
| `?view=plan` | the whole graph: every epic, banded by milestone, tracks side by side, laid out as rows of milestone blocks, the graph's critical path marked |
| `?view=milestones` | every tracked milestone, an edge from each milestone it opens after |
| `?view=scope&milestone=<m>` | `tp epic scope <m>`'s closure, banded by milestone, its critical path marked |
| `?view=neighbourhood&epic=<id>[&depth=<n>]` | the epic, what it depends on and what depends on it, `depth` steps each way (default 2) |
| `?view=tasks&file=<task file>` | one task file's tasks, done ones too, with no bands: each tree of the forest laid out narrow, a node's childless dependents stacked in one column, and the trees stacked about √n columns wide so the picture reads down the page, the tasks no edge touches in a grid below; `pack` is accepted and the trees are always tree-packed; `file` is a path exactly as `tp export --list` prints it, any other answering 404 with code 4, as `/api/export` does; it needs no epic graph |

The refusals, each tp's `{error, code, hint}`: no `view` or one outside the set, `view` given twice,
a parameter the view does not take, a parameter given twice, a missing or empty `milestone` or
`epic`, a `depth` that is not an integer, or a `pack` other than `rows` or `tree` answer 400 with
code 2. `milestone` and `epic` are looked up among the milestones a track lists and the graph's epic
ids, never built into a path, and one the graph does not hold answers 404 with code 4. `depth` is
clamped to 1-4, an integer of any size included. An error echoes a value of the query cut to its
first 80 characters. A graph that cannot be read answers as `tp epic export` exits.

The answer is `{view, milestone?, epic?, depth?, layers, packing, columns, bands?, height?, rows?, blocks?, dividers?, nodes, edges}`:
`milestone` for `scope`, `epic` and the clamped `depth` for `neighbourhood`; `layers` the number of
layers; `packing` the `pack` used and `columns` the width in columns, in `plan` the map's (its
blocks from column 0 to `columns` - 1), not the forest's; `bands`, for `plan` and
`scope`, `[{milestone, with?, from_layer, to_layer}]`, each milestone a run of consecutive layers,
`with` listing the milestones that share the run (below). For `plan` only (unreleased), the map
below, in column (x) and y units: `height` its y units; `rows`
`[{from_layer, to_layer, from_y, to_y, lines, milestones, count}]`, `milestones` its distinct
milestones and `count` its epics; `blocks` `[{milestone, row, line, line_y, from_layer, to_layer,
from_col, to_col, from_y, to_y, count}]`, one per milestone per row, `line_y` its line's label y,
the rest inclusive spans and `count` its own epics; and `dividers` `[{row, line, x, from_y, to_y}]`,
one through the middle of each gap between two blocks of a line. `nodes` lists each node by layer, then
column: `{id, title?, state?, status?, hold?, downstream?, layer, col, x?, y?}`, `layer` a small integer from
0, `col` a column from 0, fractional under `pack=tree`, and in `plan` `x` and `y` its place on the
map: `x` a column index from 0 (below `columns`, a multiple of 0.5: a line centred in the map's width, or a layer centred in its block, sits on `.5`), `y` a whole
row, a line's label header one row. A block's `from_col`/`to_col` are its leftmost and rightmost
nodes' `x`, and a divider's `x` the middle of the gap. On an epic node, and never on a milestone
node (v1.28.0): `title`; `state` its lifecycle, `tp epic export`'s `status` (`planned`, `claimed`,
`specced`, `in_progress`, `done`); `status` the mark the dashboard's map colours it by, derived from
the export's fields as the page derives it: past `planned` the lifecycle itself (`claimed`,
`specced`, `in_progress`, `done`), and for a planned epic `moot`, `held` (an undone condition among
its dependencies), `blocked` (an undone dependency), `waiting` (its milestone not open) or `ready`,
in that order; `hold` `held` or `blocked` on an epic past planned and not done that is also held or
blocked, which the map draws over its mark; `downstream` the export's
`{longest_chain, dependents, dependents_open}`, the counts the drawer shows, absent where the export
leaves it out. Plus, in `plan` the epic's `milestone`, in `scope` `deferrable`
(`tp epic scope`'s closure mark; an epic's milestone is in `tp epic export`, its any-of group on
its edges), in `neighbourhood` the epic's `milestone`, which the view has no band for, and
`centre: true` on the epic asked for; for a milestone, `epics` and `done` (its work epics and those
done), `inbound` (the dependency edges from other milestones' epics into its epics, an any-of member
one each) and `open`. `edges` is `[{from, to, critical?, any_of?, role}]`: from a dependency to its
dependent (in `milestones`, from a milestone to one that opens after it), `critical: true` on an
edge between two consecutive epics of the critical path drawn (the scope's own, or the graph's in
`plan` and `neighbourhood`), `any_of` naming the group of an edge from an any-of member, and `role`
its place in the forest below: `tree`, `cross` or `back`.

`tp epic layout` prints the same answer without a server, each query parameter a flag of the same
name (`--view`, default `plan`, `--milestone`, `--epic`, `--depth`, `--pack`): one function derives
both, so the command's JSON and the endpoint's body are equal for one graph.

A node's layer is its dependency depth: its longest path over the view's edges. In `plan` and
`scope` each band's layers come from the longest path among that band's own epics; a band starts
right after the bands it depends on and the band before it in its own track, so the tracks share
layers. Two milestones can depend on each other through different epics while the epic graph stays
acyclic (an epic of A on one of B, another of B on another of A): no order of the two bands keeps
every edge pointing forward, so milestones on such a cycle share one band, `with` naming the rest
after the first in closure order, and its epics' layers come from the longest path over all their
edges.

The columns come from a forest. Each node takes one primary parent: of the edges into it from an
earlier layer and from its own track, one on the critical path, then the one from the deepest
layer, then the earliest in graph-file order. In `scope` and `neighbourhood` that path is the one
marked; in `plan` it is the graph's critical path with every epic counted open, so finishing an
epic never moves a node to another layer or column, while `critical` still marks the live path.
A parent sits over its child on that path, and under `pack=rows` a node on it takes its parent's
column, so the path runs down one column.
In `milestones` a milestone's track is its group. That edge is a `tree` edge; any other edge pointing down the layers is `cross`, and
an edge that points up or along a layer, which only a cycle leaves, is `back`. A node with no
such edge, none into it or all from other tracks, is a root. The roots are grouped by track, and
`pack=tree` gives every leaf its own column and centres each parent over its children, so subtrees
never overlap; `pack=rows` keeps that left-to-right order but squeezes each layer into the width of
the fullest one, or of 0.4 columns per layer when that is wider and the tree is wider still. One
graph always lays out alike.

The plan's map (unreleased) lays the forest out again for reading, and leaves `layer` and `col`
as they are. Bands that share a layer, directly or through another band, make one row. Each
milestone with an epic in a row is one block of it, single-milestone rows included, the blocks in
the order of their epics' mean forest column. A block is as wide as its fullest layer, up to 8
columns; a fuller layer folds onto two or three sub-lines (the block 8 columns wide, or a third
of that layer where that is wider), and inside a block each layer's epics keep their forest order,
centred. Blocks sit 1 empty column apart and wrap, like text, onto another line of the row where
the next would pass the forest's width, each line centred, so the map is never wider than the
forest; its widest line then starts at column 0. Every
line keeps one y above its first layer for its labels, and the blocks of a line start level: each
starts at the line's first y below it, whatever layer its first epic takes, and its own layers
follow in order, as many y each as its folds need, so a block keeps its shape and the line is as
tall as its tallest block. An edge inside a block points down; an edge between two blocks of a line,
or into an earlier line of the same row, can point up.

The page's graph card draws these views with deck.gl, vendored as
`/vendor/deckgl-9.3.12.min.js`, the one file served under `/vendor/`, gzip-compressed to a client
that accepts it, cached as immutable and revalidated by its ETag. The page asks for its own
scripts, styles and words with `?v=<stamp>`, a hash of the embedded files, and is itself served
`no-cache`, so a browser never runs one tp version's script beside another's. The renderer loads
when the card first scrolls into view, and a browser without WebGL2 gets a message instead. Its
place lives in the address: `gv` the mode (`milestones`, `scope` or `neighbourhood`; none for
`plan`), `gm` the gate milestone, `gd` the depth, `cross=1` with cross edges shown and `q` the
search, each only when it is not the default; the card draws `pack=rows` and offers no packing
control. An edge of the critical path is drawn whatever
its role; cross edges wait for the toggle.

**The summary** is the page's own payload, figures no command prints; its keys are not a versioned
contract:

- `rounds`: per epic review slice, keyed by its state directory name (`tp epic export`'s
  `slices[].dir`), `[{round, total, by_role}]` in round order, every finding counted whatever its
  disposition, a finding naming no role under `unattributed`.
- `band`: `{stages, phases, phases_of}`. `stages` counts work epics per status (`planned`, `claimed`,
  `specced`, `in_progress`, `done`); `phases` counts per spec phase (`review`, `decompose`,
  `implement`, `audit`, `release`) each work epic with a bound file once, at its earliest bound file's
  phase, and `phases_of` reads `epics`. With no graph, or one with no epic, `phases` counts task files
  instead and `phases_of` reads `task_files`. Both maps carry every key of their axis.
- `release_impact`: per task file, by repo-relative path, `{frees, gates}`: the epics that would no
  longer be blocked once this file's epic is done, and `[{milestone, members_done,
  members_done_after, members}]` for each gate whose done count would move. A bound file carries its
  epic's impact only when every other file bound to that epic is at `release`; an unbound file
  carries `{frees: [], gates: []}`.
- `plan`: `{figures, ready, operator_conditions, operator_groups, waiting, most_waited_on}`;
  `operator_groups` is `[{epic, any_of}]`, each unsatisfied any-of group of conditions a not-done work
  epic of an open milestone, not a deferrable member, waits on: the operator records one of them.
  `figures` is `{work, ready, blocked, held, done, share_done, critical_path, operator_queue,
  open_loops, stale_loops, throughput}` over work epics, `operator_queue` counting actionable
  conditions, those groups, gates awaiting `--met`, threshold rewrites and the slices whose
  `grantable` is true, `open_loops` the epic review slices not `done`, `stale_loops` (v1.13.0) those of
  them a re-review alone settles: `stale` (a graph edit changed their units since their last round),
  otherwise done (enough clean rounds, no blocking finding open) and not at their cap. Every other
  slice of `open_loops` needs something else: a round; or, `in_flight`, its emitted round recorded,
  not a new one; or, stale at its cap, the grant `operator_queue` counts it for.
  `throughput` is `[{week, done}]` over every
  milestone. `waiting` leaves `deferrable` gate members out, as `tp epic status`'s and `export`'s
  `blocked` do, and `operator_conditions` is `tp epic ready`'s actionable conditions (v1.8.0: none
  deferrable, none only deferrable work waits on). Empty with no graph.
- `series`: work epics per stage per UTC day, `[{date, planned, claimed, specced, in_progress, done,
  unknown}]`, from the first recorded event's day to the last's. An epic is claimed at `claimed.at`,
  specced at the earliest `bound_at` of its bound files when every one carries it, in progress at the
  earliest `started_at` of their wip or done tasks, and done at `done_at`; while a stage it reached at
  a time tp did not record may already hold it, it counts under `unknown`, never on a guessed day.
  `[]` with no graph or no recorded event.
- `matrix`: the milestone matrix, `[{from, to, edges, done}]`, one cell per pair of milestones a
  dependency edge joins, from the dependent epic's milestone to its dependency's, in track order:
  `edges` counts the edges, each member of an any-of group as one, and `done` those whose dependency
  is done. An edge inside one milestone has no cell. `[]` with no graph.

### Exit codes

| Command | 0 | 1 | 2 | 3 |
|---------|---|---|---|---|
| `tp export` | printed | — | usage | no task file (the hint names `--file` and `tp init`), or one that cannot be read (the hint names the file and `tp validate`) |
| `tp export --list` | printed, `files: []` with no task file; a malformed file keeps its row | — | usage | — |
| `tp dashboard` | interrupted after serving | the port cannot be bound: a `--port` port taken (address in use), or another listen error reported as itself; the message names the port | `--port` outside 1-65535; `TP_UNATTENDED` | neither a graph file nor a task file (the hint names `tp epic set` and `tp init`) |

`tp export` and `--list` run under `TP_UNATTENDED`, since they write nothing; `tp dashboard` does not,
since it serves until interrupted.
