package engine

import (
	"fmt"

	"github.com/deligoez/tp/internal/model"
)

// lintEpicLiveAfterOpensLater reports each live_after entry a gate waits on
// (liveHoldWaits) whose target sits in a milestone that opens after that
// gate, transitively over the effective opens_after: the gate waits on the
// target and the target's milestone waits on the gate, so neither moves. The
// wait is the holder's own as a member of a gate that holds live, or a
// condition's that carries the hold and is a member of the gate.
func lintEpicLiveAfterOpensLater(g *model.EpicGraph) []EpicLintFinding {
	after := EffectiveOpensAfter(g)
	byID := epicMilestones(g)
	waits, _ := liveHoldWaits(g)
	var out []EpicLintFinding
	for _, w := range waits {
		i := epicIndex(g, w.Holder)
		if i < 0 {
			continue
		}
		for _, l := range g.Epics[i].LiveAfter {
			later, ok := byID[l.ID]
			if !ok || later == w.Gate || !opensAfterClosure(after, later)[w.Gate] {
				continue
			}
			who := fmt.Sprintf("gate member %q of milestone %q", w.Holder, w.Gate)
			ids := []string{w.Holder, l.ID}
			switch {
			case w.Via != "" && w.Via == w.Member:
				who = fmt.Sprintf("%q, whose hold the gate member %q of milestone %q carries,", w.Holder, w.Via, w.Gate)
				ids = append(ids, w.Via)
			case w.Via != "":
				who = fmt.Sprintf("%q, whose hold condition %q carries, which gate member %q of milestone %q depends on,", w.Holder, w.Via, w.Member, w.Gate)
				ids = append(ids, w.Via, w.Member)
			}
			out = append(out, epicError(EpicRuleLiveAfterOpensLater,
				fmt.Sprintf("%s goes live after %q, in milestone %q, which opens after that gate: neither can move",
					who, l.ID, later), ids...))
		}
	}
	return out
}

// lintEpicLiveAfterUnenforced warns on each epic with a live_after that no
// gate holds and no condition carries (liveHoldWaits): the hold would be read
// nowhere.
func lintEpicLiveAfterUnenforced(g *model.EpicGraph) []EpicLintFinding {
	_, enforced := liveHoldWaits(g)
	var out []EpicLintFinding
	for i := range g.Epics {
		e := &g.Epics[i]
		if len(e.LiveAfter) == 0 || enforced[e.ID] {
			continue
		}
		out = append(out, epicWarning(EpicRuleLiveAfterUnenforced, fmt.Sprintf(
			"epic %q goes live after other epics, but no gate holds it and no condition carries it: make it a member of a gate, or a dependency of the release condition, or name that condition in its gate's live_holds_on",
			e.ID), e.ID))
	}
	return out
}

// lintEpicLiveHoldsOn reports each tracked gate whose live_holds_on names no
// epic of the graph, or one that is no condition: only a condition's done
// record can carry a release hold.
func lintEpicLiveHoldsOn(g *model.EpicGraph) []EpicLintFinding {
	byID := epicsByID(g)
	var out []EpicLintFinding
	for _, m := range trackedMilestones(g) {
		c := g.Gates[m].LiveHoldsOn
		if c == "" {
			continue
		}
		var msg string
		switch e := byID[c]; {
		case e == nil:
			msg = fmt.Sprintf("the gate of %q hands its live holds to %q, which names no epic", m, c)
		case !e.Condition:
			msg = fmt.Sprintf("the gate of %q hands its live holds to %q, which is no condition", m, c)
		default:
			continue
		}
		f := epicError(EpicRuleLiveHoldsOn, msg)
		f.Names = []string{m}
		out = append(out, f)
	}
	return out
}

// lintEpicLiveAfterShape reports each live_after entry that names the epic
// itself, one of its plain depends_on targets (the edge already holds the
// work, so the release hold adds nothing), or a target named before.
func lintEpicLiveAfterShape(g *model.EpicGraph) []EpicLintFinding {
	var out []EpicLintFinding
	for i := range g.Epics {
		e := &g.Epics[i]
		deps := map[string]bool{}
		for _, d := range e.DependsOn {
			if !d.IsGroup() {
				deps[d.ID] = true
			}
		}
		seen := map[string]bool{}
		for _, l := range e.LiveAfter {
			var msg string
			switch {
			case l.ID == e.ID:
				msg = fmt.Sprintf("epic %q goes live after itself", e.ID)
			case deps[l.ID]:
				msg = fmt.Sprintf("epic %q goes live after %q, and already depends on %q", e.ID, l.ID, l.ID)
			case seen[l.ID]:
				msg = fmt.Sprintf("epic %q's live_after names %q twice", e.ID, l.ID)
			}
			seen[l.ID] = true
			if msg != "" {
				out = append(out, epicError(EpicRuleLiveAfterShape, msg, e.ID, l.ID))
			}
		}
	}
	return out
}
