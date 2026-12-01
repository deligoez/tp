# Renaming an epic: `tp epic rename <old> <new>`

**Decision.** `tp epic rename <old> <new>`, and an apply row `{"op":"rename","from":…,"to":…}`, rename
an epic id in one locked write. The requesting project renamed epics by hand and by remove-and-add:
the first misses references, the second drops the edges into the epic and every gate membership.

- The id changes in every place the graph stores one: the epic, `depends_on` edges and any-of
  members, `live_after` targets, each gate's `members`, `deferrable` and `live_holds_on`, each
  `tag_checks` provider and each `forbidden_edges` selector. Renaming back restores the file byte for
  byte, and a rename adds no lint error.
- Task files bound to the old id are rebound to the new one, keeping `bound_at`: the binding is the
  same, only its name changed. That rewrites a binding, the operator's `epic-binding` decision, so
  under `TP_UNATTENDED` the command exits 2.
- Text is content and is never rewritten. The payload's `mentions` names every epic field and gate
  field whose text still names the old id as a whole id, so the operator can edit what should follow.
- Refusals write nothing: an absent old id exits 4; an empty new id, the same id, or one another epic
  carries exits 1.
- In an apply payload, later rows name the epic by its new id, and a chain of renames rebinds each
  file once, to the last name.

**Alternatives not taken.** Rewriting the graph only and leaving bound files to `tp set --epic`: the
operator chose the files too, since a binding naming an absent epic is a lint finding the next reader
must repair. Rewriting text mentions: an id inside prose may be a word, and the operator wrote it.

**Non-goals.** Review state is not carried: the old id's `--epic` slice stays behind, and a slice
holding the epic sees its text changed and reviews it again. A bound file outside the repository is
not rebound; one inside it that cannot be read stops the rename (exit 3) before the graph is written.
One that can be read but not written is left behind: the others are still rebound, and the refusal
names each file left with the command that rebinds it. The graph write and the file writes are not
one transaction. Text output (`--text`) is not provided.
