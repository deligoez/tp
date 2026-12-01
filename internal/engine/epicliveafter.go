package engine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/deligoez/tp/internal/model"
)

// LiveHeldBy returns the live_after targets of epic id that are not done:
// what holds it from going live (spec/backlog/live-after.md). It never holds
// the work; nil when nothing does or g holds no such epic. states is
// DeriveEpicStates' result.
func LiveHeldBy(g *model.EpicGraph, id string, states map[string]EpicState) []string {
	i := epicIndex(g, id)
	if i < 0 {
		return nil
	}
	var out []string
	for _, l := range g.Epics[i].LiveAfter {
		if states[l.ID].Status != EpicStatusDone {
			out = append(out, l.ID)
		}
	}
	return out
}

// GateHoldsLive reports whether milestone's gate holds its members' live_after
// targets itself: true unless the gate names a condition in live_holds_on,
// which then carries them (spec/backlog/live-holds-on.md).
func GateHoldsLive(g *model.EpicGraph, milestone string) bool {
	return g.Gates[milestone].LiveHoldsOn == ""
}

// gateLiveHeldReason is liveHeldReason over milestone's members when the gate
// holds them itself, else "".
func gateLiveHeldReason(g *model.EpicGraph, milestone string, members []string, states map[string]EpicState) string {
	if !GateHoldsLive(g, milestone) {
		return ""
	}
	return liveHeldReason(g, members, states)
}

// conditionLiveHolders returns, in graph order and once each, the epics whose
// live_after holds condition c's done waits on: its direct dependencies, and
// the effective members (deferrable ones left out) of every gate whose
// live_holds_on names c.
func conditionLiveHolders(g *model.EpicGraph, c *model.Epic) []string {
	var out []string
	seen := map[string]bool{}
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, d := range c.DependsOn {
		for _, id := range d.Names() {
			add(id)
		}
	}
	for _, m := range trackedMilestones(g) {
		if g.Gates[m].LiveHoldsOn != c.ID {
			continue
		}
		members, deferrable := GateMembers(g, m)
		for _, id := range members {
			if !slices.Contains(deferrable, id) {
				add(id)
			}
		}
	}
	return out
}

// liveHoldWait is one gate waiting on a holder's live_after targets: the
// holder is an effective member of the gate, which holds live itself, or
// Via names the condition carrying the hold that is an effective member of
// the gate.
type liveHoldWait struct {
	Holder, Gate, Via string
	// Member is the gate member the wait runs through: the holder, Via, or a
	// member depending on Via through plain edges.
	Member string
}

// liveHoldWaits returns every gate wait on a live_after hold, in tracked
// milestone order, and the set of holders something enforces: a gate that
// holds live itself, or a condition not yet done carrying the hold, a gate
// member or not. A gate waits on the holds a condition carries when that
// condition, not yet done, is an effective member or one of its pending
// plain-edge dependencies (pendingDependencyClosure): the member cannot be
// done before the condition is.
func liveHoldWaits(g *model.EpicGraph) (waits []liveHoldWait, enforced map[string]bool) {
	carried, enforced := carriedLiveHolds(g)
	for _, m := range trackedMilestones(g) {
		members, deferrable := GateMembers(g, m)
		for _, id := range members {
			if slices.Contains(deferrable, id) {
				continue
			}
			if GateHoldsLive(g, m) {
				enforced[id] = true
				waits = append(waits, liveHoldWait{Holder: id, Gate: m, Member: id})
			}
			for _, via := range pendingDependencyClosure(g, id) {
				for _, h := range carried[via] {
					waits = append(waits, liveHoldWait{Holder: h, Gate: m, Via: via, Member: id})
				}
			}
		}
	}
	return waits, enforced
}

// carriedLiveHolds maps each condition to the holders it carries
// (conditionLiveHolders), and marks a holder enforced when a condition not
// yet done carries it.
func carriedLiveHolds(g *model.EpicGraph) (carried map[string][]string, enforced map[string]bool) {
	carried, enforced = map[string][]string{}, map[string]bool{}
	for i := range g.Epics {
		if c := &g.Epics[i]; c.Condition {
			carried[c.ID] = conditionLiveHolders(g, c)
			for _, h := range carried[c.ID] {
				enforced[h] = enforced[h] || c.Done == nil
			}
		}
	}
	return carried, enforced
}

// pendingDependencyClosure returns id and every epic it must wait for
// transitively, id first and then in the order the walk meets them, once
// each: the walk follows plain edges only, since an any-of group can be
// satisfied by another member, and stops at a done epic, which waits for
// nothing more. A done id gives an empty closure.
func pendingDependencyClosure(g *model.EpicGraph, id string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(dep string) {
		if k := epicIndex(g, dep); !seen[dep] && k >= 0 && g.Epics[k].Done == nil {
			seen[dep] = true
			out = append(out, dep)
		}
	}
	add(id)
	for i := 0; i < len(out); i++ {
		for _, d := range g.Epics[epicIndex(g, out[i])].DependsOn {
			if !d.IsGroup() {
				add(d.ID)
			}
		}
	}
	return out
}

// conditionLiveHeldReason is RecordEpicDone's reason for refusing condition
// c: the holds of its direct dependencies, then those each gate naming c in
// live_holds_on hands it, naming the gate; "" when nothing is held.
func conditionLiveHeldReason(g *model.EpicGraph, c *model.Epic, states map[string]EpicState) string {
	var direct []string
	for _, d := range c.DependsOn {
		direct = append(direct, d.Names()...)
	}
	parts := []string{}
	if r := liveHeldReason(g, direct, states); r != "" {
		parts = append(parts, r)
	}
	for _, m := range trackedMilestones(g) {
		if g.Gates[m].LiveHoldsOn != c.ID {
			continue
		}
		members, deferrable := GateMembers(g, m)
		effective := slices.DeleteFunc(slices.Clone(members), func(id string) bool { return slices.Contains(deferrable, id) })
		if r := liveHeldReason(g, effective, states); r != "" {
			parts = append(parts, fmt.Sprintf("gate %q hands it its members' live holds (live_holds_on): %s", m, r))
		}
	}
	return strings.Join(parts, "; ")
}

// liveHeldReason names each of ids that LiveHeldBy holds, with its targets,
// as a refusal's reason; "" when none is held.
func liveHeldReason(g *model.EpicGraph, ids []string, states map[string]EpicState) string {
	var parts []string
	for _, id := range ids {
		by := LiveHeldBy(g, id, states)
		if len(by) == 0 {
			continue
		}
		quoted := make([]string, len(by))
		for j, t := range by {
			quoted[j] = fmt.Sprintf("%q", t)
		}
		parts = append(parts, fmt.Sprintf("%q goes live after %s, not done", id, strings.Join(quoted, ", ")))
	}
	return strings.Join(parts, "; ")
}
