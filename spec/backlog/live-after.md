# A release-only edge: `live_after`

**Decision.** An epic gains an optional `live_after: [{id, why}]`: epics that must be done before
this one goes live, though not before it is built. The requesting project hit the case with a
feature that can be built and tested without a lawyer-written text but must not be switched on
without it. A `depends_on` edge made the feature unstartable; dropping the edge and writing the
relation into the acceptance text hid it from tp.

**What the edge does.**

- It never blocks work. `tp epic ready`, `tp next`, the critical path, downstream counts, the
  actionable conditions and the plan map's layout read `depends_on` and do not read `live_after`.
  The holding epic can be claimed, built and recorded done as before.
- An epic is *held* while a `live_after` target is not done. `tp epic status` lists each tracked
  milestone's held epics, `{id, by}` with `by` the targets not done, and `tp epic export` carries the
  field on each epic, so views of the plan can show it.
- **The release is where it is enforced.** `tp epic gate <milestone>` reports a held member as red,
  and `tp epic gate --met` is refused while a member is held, naming it and its targets, as it is
  refused today while a member is not done. A milestone's met record is the release; a feature that
  needs a text before it goes live therefore cannot ship without it. A held deferrable epic is
  reported and does not block the met record, as a deferrable epic that is not done does not.
- `tp epic done` on a **condition** is refused while an epic the condition depends on directly is
  held. A go-live condition that names the features it switches on cannot be recorded before their
  texts exist.
- The rest is reference integrity, the same as `depends_on`: a target must be an epic of the graph,
  not the epic itself, and not also a `depends_on` edge of the same epic (lint errors). Writers
  that take `depends_on` take `live_after` the same way (`tp epic add`, its bulk rows, `tp epic set
  <id> live_after=`, `tp epic import`, `tp epic apply`). `tp epic remove` of a target refuses
  without `--force` and names the holder; with `--force` it drops the edges to it.

**Alternatives not taken.**

- *A `kind` on `depends_on` entries* (`{id, why, kind: "release"}`), as the request suggested. Every
  reader of `depends_on` (ready, next, toposort, critical path, downstream, layout, closure, the epic
  review) would have to learn to skip one kind, and a reader that did not would block work it must
  not. A separate field is non-blocking for every reader that does not know it.
- *Refusing the holder's own `done`*, or requiring a flag on it. The epic is built when it is done;
  holding back the record would hide finished work from the plan. The release decision is the gate's
  met record and the go-live condition's done record, so the refusal sits there.
- *A start field for operator-timed work* (`starts_on`). A dependency on a condition already says it,
  with the done record as when and why; REFERENCE.md documents the pattern.

**Non-goals.** No override flag for the refusals: removing the edge is the escape, and an override
would be a new operator decision for `tp run`. No any-of groups in `live_after`. No `tp epic link`
flag in this release; `tp epic set <id> live_after=` replaces the list. Task files and `tp next` are
untouched: a held epic's tasks run as before.
