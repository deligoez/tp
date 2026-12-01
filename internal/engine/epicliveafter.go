package engine

import (
	"fmt"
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
