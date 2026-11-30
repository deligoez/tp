# Run time statistics in the pane

**Decision.** `tp run --status` and `tp now` carry a `time` object on the run, and `tp now` carries
the cycle's round counts and an estimate of the work ahead. The pane's Run view draws them. The
operator asked for all four groups (time by kind, phase timeline, gates and waits, pace and
estimate) plus the number of review and audit rounds and how long they took.

**What each number is, and what it is not.**

- *By kind*: the summed duration of the run's finished attempts per unit kind. It is unit time,
  not wall-clock time: pooled units overlap, so the kinds add up to more than the run's time.
- *Phases*: per phase, from the first unit's start to the last unit's end, or to now while a unit
  of it runs. It is wall-clock time.
- *Rounds*: the count is the cycle's, read from the round state, so rounds a previous run or a
  person drove count too. A duration is given only for a round this run drove: from its first role
  unit's start to its record unit's end. `recorded_at` has no start, so gaps between recorded rounds
  would include repair and idle time and are not shown as durations.
- *Gates*: summed gate time and waits for a gate slot, from the rows and the main-branch gates.
  These are recorded only under a gate cap. With none recorded, the line is omitted rather than
  shown as zero.
- *Pace*: the run's wall-clock time per finished attempt.
- *Ahead*: in the implement phase only, the remaining tasks' estimates scaled by the median ratio of
  actual to estimated time over the done tasks git sees in the repository. It needs at least five
  measured tasks; with fewer, the raw estimate is shown and says so. Tasks with an implicit duration
  are left out, as `tp report` leaves them out. It is work time, not a finish time: a pool runs
  several tasks at once. In audit, the number of rounds left is unknowable, so nothing is estimated.

**Alternatives not taken.** A finish time derived from the pool width: the width varies with
`touches` and dependencies, so the figure would look precise without being so. An audit-phase
estimate from the clean-round count: a round can always find more.

**Non-goals.** No new state is written: every figure is derived from the run state, the round
state and the task files at read time.
