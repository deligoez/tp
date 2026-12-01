package engine

import (
	"fmt"
	"slices"
	"strings"

	"github.com/deligoez/tp/internal/model"
)

// milestonePos is a milestone's place: its track and its index in that track.
type milestonePos struct {
	track, index int
}

// milestonePositions maps each milestone name to its first place in the
// tracks; a repeated name is duplicate-name's finding, not a second place.
func milestonePositions(g *model.EpicGraph) map[string]milestonePos {
	pos := map[string]milestonePos{}
	for t, track := range g.Milestones {
		for i, m := range track {
			if _, ok := pos[m]; !ok {
				pos[m] = milestonePos{track: t, index: i}
			}
		}
	}
	return pos
}

// epicMilestones maps each epic id to the milestone of its first definition;
// a repeated id is duplicate-name's finding.
func epicMilestones(g *model.EpicGraph) map[string]string {
	byID := make(map[string]string, len(g.Epics))
	for i := range g.Epics {
		e := &g.Epics[i]
		if _, ok := byID[e.ID]; !ok {
			byID[e.ID] = e.Milestone
		}
	}
	return byID
}

// lintEpicMissingWhy reports each edge, and each any-of group, whose one why
// is absent or blank once trimmed, whether or not its targets exist.
func lintEpicMissingWhy(g *model.EpicGraph) []EpicLintFinding {
	var out []EpicLintFinding
	for i := range g.Epics {
		e := &g.Epics[i]
		for _, d := range e.DependsOn {
			if strings.TrimSpace(d.Why) == "" {
				out = append(out, epicError(EpicRuleMissingWhy,
					fmt.Sprintf("edge %q -> %s has no why", e.ID, epicDepLabel(d)), append([]string{e.ID}, d.Names()...)...))
			}
		}
		for _, l := range e.LiveAfter {
			if strings.TrimSpace(l.Why) == "" {
				out = append(out, epicError(EpicRuleMissingWhy,
					fmt.Sprintf("live_after %q -> %q has no why", e.ID, l.ID), e.ID, l.ID))
			}
		}
	}
	return out
}

// lintEpicMilestones reports each epic whose milestone is absent or in no
// track, then each edge to an epic in a later milestone of the same track.
func lintEpicMilestones(g *model.EpicGraph) []EpicLintFinding {
	pos := milestonePositions(g)
	var out []EpicLintFinding
	for i := range g.Epics {
		e := &g.Epics[i]
		if _, ok := pos[e.Milestone]; !ok {
			out = append(out, epicNamedError(EpicRuleUnknownMilestone,
				fmt.Sprintf("epic %q has milestone %q, which is in no track", e.ID, e.Milestone), []string{e.Milestone}, e.ID))
		}
	}
	byID := epicMilestones(g)
	for i := range g.Epics {
		out = append(out, lintLaterMilestoneEdges(&g.Epics[i], pos, byID)...)
	}
	return out
}

// lintLaterMilestoneEdges reports e's edges to an epic in a later milestone
// of e's own track, and each group of e whose every member is in one. Edges
// across tracks are free, and an edge an unknown milestone or a dangling
// target leaves unordered is not compared.
func lintLaterMilestoneEdges(e *model.Epic, pos map[string]milestonePos, byID map[string]string) []EpicLintFinding {
	from, ok := pos[e.Milestone]
	if !ok {
		return nil
	}
	later := func(id string) (string, bool) {
		m, known := byID[id]
		to, placed := pos[m]
		return m, known && placed && to.track == from.track && to.index > from.index
	}
	var out []EpicLintFinding
	for _, d := range e.DependsOn {
		if d.IsGroup() {
			out = append(out, laterMilestoneGroup(e, d, later)...)
			continue
		}
		if m, isLater := later(d.ID); isLater {
			out = append(out, epicNamedError(EpicRuleLaterMilestoneDependency,
				fmt.Sprintf("epic %q in %q depends on %q in the later milestone %q", e.ID, e.Milestone, d.ID, m),
				[]string{e.Milestone, m}, e.ID, d.ID))
		}
	}
	return out
}

// laterMilestoneGroup is the later-milestone-dependency finding on e's group
// d when every member is in a later milestone of e's track (spec/1.7.0.md
// §7), as later tells; none when one member can be done first.
func laterMilestoneGroup(e *model.Epic, d model.EpicDep, later func(id string) (string, bool)) []EpicLintFinding {
	members := d.Members()
	if len(members) == 0 {
		return nil
	}
	names := []string{e.Milestone}
	where := make([]string, 0, len(members))
	for _, id := range members {
		m, isLater := later(id)
		if !isLater {
			return nil
		}
		names = append(names, m)
		where = append(where, fmt.Sprintf("%s in %q", id, m))
	}
	f := epicNamedError(EpicRuleLaterMilestoneDependency,
		fmt.Sprintf("epic %q in %q depends on %s, and every member is in a later milestone: %s",
			e.ID, e.Milestone, epicDepLabel(d), strings.Join(where, ", ")),
		names, append([]string{e.ID}, members...)...)
	f.Names = slices.Compact(f.Names)
	return []EpicLintFinding{f}
}

// lintEpicGateMembers reports each gate member whose epic is in another
// milestone than the gate's. A gate is its milestone's exit list, so when
// every member sits in one other milestone the gate was keyed by the
// milestone it opens and the message names the key it belongs under. A gates
// key naming no milestone and a member naming no epic are
// dangling-reference's findings, not this rule's.
func lintEpicGateMembers(g *model.EpicGraph) []EpicLintFinding {
	pos := milestonePositions(g)
	byID := epicMilestones(g)
	var out []EpicLintFinding
	for _, name := range sortedMapKeys(g.Gates) {
		if _, ok := pos[name]; !ok {
			continue
		}
		gate := g.Gates[name]
		hint := gateKeyHint(name, gate.Members, byID)
		out = append(out, gateListOutside(name, "member", hint, gate.Members, byID)...)
		out = append(out, gateListOutside(name, "deferrable", "", gate.Deferrable, byID)...)
		out = append(out, gateMembersDeferrable(name, &gate)...)
	}
	return out
}

// gateMembersDeferrable reports each id an explicit members list shares with
// the gate's deferrable list. An implicit list never does: it leaves the
// deferrable epics out (GateMembers).
func gateMembersDeferrable(name string, gate *model.EpicGate) []EpicLintFinding {
	var out []EpicLintFinding
	for _, id := range gate.Members {
		if slices.Contains(gate.Deferrable, id) {
			out = append(out, epicNamedError(EpicRuleGateMemberDeferrable,
				fmt.Sprintf("gate %q lists %q both as a member and as deferrable, and a deferrable epic never holds a gate", name, id), []string{name}, id))
		}
	}
	return out
}

// gateListOutside reports each id of one gate list whose epic is in another
// milestone than the gate's; field names the list in the message.
func gateListOutside(name, field, hint string, ids []string, byID map[string]string) []EpicLintFinding {
	var out []EpicLintFinding
	for _, id := range ids {
		if m, ok := byID[id]; ok && m != name {
			out = append(out, epicNamedError(EpicRuleGateMemberOutsideMilestone,
				fmt.Sprintf("gate %q %s %q is in milestone %q%s", name, field, id, m, hint), []string{name}, id))
		}
	}
	return out
}

// gateKeyHint names the key a gate belongs under when every member it names
// that exists sits in one milestone other than the key's; otherwise "".
func gateKeyHint(name string, members []string, byID map[string]string) string {
	other := ""
	for _, id := range members {
		m, ok := byID[id]
		if !ok {
			continue
		}
		if m == name || (other != "" && m != other) {
			return ""
		}
		other = m
	}
	if other == "" {
		return ""
	}
	return fmt.Sprintf("; a gate is keyed by the milestone its members are in (did you mean gates.%q?)", other)
}
