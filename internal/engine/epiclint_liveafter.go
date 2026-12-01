package engine

import (
	"fmt"

	"github.com/deligoez/tp/internal/model"
)

// lintEpicLiveAfterOpensLater reports each live_after entry of an effective
// gate member whose target sits in a milestone that opens after the member's
// own, transitively over the effective opens_after: the gate waits on the
// target and the target's milestone waits on the gate, so neither moves.
func lintEpicLiveAfterOpensLater(g *model.EpicGraph) []EpicLintFinding {
	after := EffectiveOpensAfter(g)
	byID := epicMilestones(g)
	var out []EpicLintFinding
	for _, m := range trackedMilestones(g) {
		members, _ := GateMembers(g, m)
		for _, id := range members {
			i := epicIndex(g, id)
			if i < 0 {
				continue
			}
			for _, l := range g.Epics[i].LiveAfter {
				later, ok := byID[l.ID]
				if !ok || later == m || !opensAfterClosure(after, later)[m] {
					continue
				}
				out = append(out, epicError(EpicRuleLiveAfterOpensLater,
					fmt.Sprintf("gate member %q of milestone %q goes live after %q, in milestone %q, which opens after that gate: neither can move",
						id, m, l.ID, later), id, l.ID))
			}
		}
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
