package engine

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/deligoez/tp/internal/model"
)

// EpicRenameRefusedError reports a rename refused before anything changed:
// an empty new id, the same id, or one another epic already carries
// (spec/backlog/epic-rename.md).
type EpicRenameRefusedError struct {
	From, To, Reason string
}

func (e *EpicRenameRefusedError) Error() string {
	return fmt.Sprintf("epic %q cannot be renamed to %q: %s", e.From, e.To, e.Reason)
}

// RenameEpic returns the mutation that renames epic from to to in every place
// the graph stores an epic id: the epic itself, every depends_on edge and
// any-of member, every live_after target, each gate's members, deferrable
// and live_holds_on, each tag check's provider, and each forbidden_edges
// selector naming the epic. Text is content and stays as written
// (EpicTextMentions reports it). It returns an *EpicNotFoundError for an
// absent from and an *EpicRenameRefusedError for an empty, unchanged or
// taken to, before changing anything.
func RenameEpic(from, to string) func(*model.EpicGraph) error {
	return func(g *model.EpicGraph) error {
		i := epicIndex(g, from)
		if i < 0 {
			return &EpicNotFoundError{ID: from}
		}
		switch {
		case strings.TrimSpace(to) == "":
			return &EpicRenameRefusedError{From: from, To: to, Reason: "the new id is empty"}
		case to == from:
			return &EpicRenameRefusedError{From: from, To: to, Reason: "it already has that id"}
		case epicIndex(g, to) >= 0:
			return &EpicRenameRefusedError{From: from, To: to, Reason: fmt.Sprintf("epic %q already exists", to)}
		}
		swap := func(id string) string {
			if id == from {
				return to
			}
			return id
		}
		g.Epics[i].ID = to
		for j := range g.Epics {
			renameEpicEdges(&g.Epics[j], swap)
		}
		for m, gate := range g.Gates {
			renameIDs(gate.Members, swap)
			renameIDs(gate.Deferrable, swap)
			gate.LiveHoldsOn = swap(gate.LiveHoldsOn)
			g.Gates[m] = gate
		}
		for tag, check := range g.TagChecks {
			check.ProvidedBy = swap(check.ProvidedBy)
			g.TagChecks[tag] = check
		}
		for k := range g.ForbiddenEdges {
			r := &g.ForbiddenEdges[k]
			r.From.Epic, r.To.Epic = swap(r.From.Epic), swap(r.To.Epic)
		}
		return nil
	}
}

// renameEpicEdges applies swap to every id e's depends_on and live_after name.
func renameEpicEdges(e *model.Epic, swap func(string) string) {
	for k := range e.DependsOn {
		d := &e.DependsOn[k]
		if d.IsGroup() {
			renameIDs(d.AnyOf, swap)
		} else {
			d.ID = swap(d.ID)
		}
	}
	for k := range e.LiveAfter {
		e.LiveAfter[k].ID = swap(e.LiveAfter[k].ID)
	}
}

// renameIDs applies swap to each id of ids in place.
func renameIDs(ids []string, swap func(string) string) {
	for k := range ids {
		ids[k] = swap(ids[k])
	}
}

// EpicMention is one place of text in the graph that still names an id:
// an epic's field (Epic, with To naming the edge's target for a why), or a
// gate's (Milestone).
type EpicMention struct {
	Epic      string `json:"epic,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Field     string `json:"field"`
	To        string `json:"to,omitempty"`
}

// EpicTextMentions lists, in graph order and then tracked milestone order,
// the text fields of g that name id as a whole id: an occurrence not
// directly preceded or followed by a letter or digit. It reads each epic's
// title, description and acceptance and each depends_on and live_after why,
// each gate's threshold and purpose, and each forbidden_edges rule's why
// (named by its index); never nil.
func EpicTextMentions(g *model.EpicGraph, id string) []EpicMention {
	out := []EpicMention{}
	for i := range g.Epics {
		out = append(out, epicTextMentions(&g.Epics[i], id)...)
	}
	for _, m := range trackedMilestones(g) {
		gate := g.Gates[m]
		for _, f := range []struct{ name, text string }{{"threshold", gate.Threshold}, {"purpose", gate.Purpose}} {
			if mentionsID(f.text, id) {
				out = append(out, EpicMention{Milestone: m, Field: f.name})
			}
		}
	}
	for k := range g.ForbiddenEdges {
		if mentionsID(g.ForbiddenEdges[k].Why, id) {
			out = append(out, EpicMention{Field: fmt.Sprintf("forbidden_edges[%d].why", k)})
		}
	}
	return out
}

// epicTextMentions is EpicTextMentions for one epic's own text: its title,
// description and acceptance, then each depends_on and live_after why.
func epicTextMentions(e *model.Epic, id string) []EpicMention {
	var out []EpicMention
	for _, f := range []struct{ name, text string }{{"title", e.Title}, {"description", e.Description}, {"acceptance", e.Acceptance}} {
		if mentionsID(f.text, id) {
			out = append(out, EpicMention{Epic: e.ID, Field: f.name})
		}
	}
	for _, d := range e.DependsOn {
		if mentionsID(d.Why, id) {
			out = append(out, EpicMention{Epic: e.ID, Field: "depends_on.why", To: epicDepName(d)})
		}
	}
	for _, l := range e.LiveAfter {
		if mentionsID(l.Why, id) {
			out = append(out, EpicMention{Epic: e.ID, Field: "live_after.why", To: l.ID})
		}
	}
	return out
}

// mentionsID reports whether text holds id with no letter or digit right
// before or after it.
func mentionsID(text, id string) bool {
	if id == "" {
		return false
	}
	for start := 0; ; {
		k := strings.Index(text[start:], id)
		if k < 0 {
			return false
		}
		at := start + k
		before, _ := utf8.DecodeLastRuneInString(text[:at])
		after, _ := utf8.DecodeRuneInString(text[at+len(id):])
		if !isWordRune(before) && !isWordRune(after) {
			return true
		}
		start = at + 1
	}
}

// isWordRune reports whether r is a letter or a digit; utf8.RuneError, the
// edge of the text, is neither.
func isWordRune(r rune) bool {
	return r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsDigit(r))
}
