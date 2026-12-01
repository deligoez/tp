# A gate hands its live holds to a release condition: `live_holds_on`

**Decision.** A gate gains an optional `live_holds_on: "<condition id>"`. In v1.38.0 a gate member's
`live_after` hold turns the gate red, because the gate's met record was taken as the release. The
requesting project releases through a condition epic instead. Its gates mean "this is built", and the
next milestone must open before the legal work behind the release is done. With the field set:

- The gate's colour, its `--met` refusal, its member count and its scope ignore the members' holds.
  The milestones opening after it can open, and `tp epic gate` still reports each member's
  `live_held_by`.
- The named condition carries the holds. Its `tp epic done` is refused, and it is not actionable
  (`live_held`), while an effective member of the gate is live-held. Deferrable members are left
  out, as they are from the gate. This adds to the v1.38.0 rule that a condition waits on its own
  direct dependencies.
- Only a condition can carry a hold: a value naming no epic, or an epic that is no condition, is the
  lint error `live-holds-on`.

**Why a named condition, not a switch.** The operator first chose `live_holds: false`. Then the
requesting graph showed that its release condition depends on the legal epics and on no feature,
and that none of the holders has a direct condition dependent. A switch would have left every hold
enforced nowhere. Naming the condition moves the enforcement instead of dropping it.

**What else reads it.**

- `live-after-opens-later` follows the enforcer. A gate waits on a hold when its member is the
  holder and the gate holds live itself, or when a condition carrying the hold, not yet done, is
  its member or a pending dependency of one through plain edges (an any-of group can be satisfied
  another way). A target in a milestone opening after that gate is an error. This also closes the v1.38.0 path
  where a gate member condition depends on a holder whose target opens later.
- The new warning `live-after-unenforced` names an epic whose `live_after` no gate holds and no
  condition carries. Measured on the requesting graph before this release, all six holders were
  deferrable members of their gates, so none of their holds was read anywhere.
- A scope's closure, and its status-blind fingerprint, take a member's targets only when the gate
  holds live itself. A condition in the closure brings the targets it carries.
- `deferrable-required`'s `live_after` branch applies only to a gate that holds live itself.
- A gate member's targets stay non-moot either way.

**Alternatives not taken.** `live_holds: false` (above). A `release_condition` per milestone: the
same enforcement keyed on the milestone rather than its gate, a second place to name one thing. A
per-graph setting: one project may release differently per track.

**Non-goals.** A gate names one condition. Deferrable members' holds are not carried.
