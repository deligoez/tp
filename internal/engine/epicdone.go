package engine

import (
	"fmt"
	"strings"
	"time"

	"github.com/deligoez/tp/internal/model"
)

// EpicDoneRefusedError reports a done record refused on an epic
// (spec/1.5.0.md §5); nothing was written.
type EpicDoneRefusedError struct {
	ID     string
	Reason string
	// LiveHeld marks the refusal of a condition whose direct dependency a
	// live_after target holds from going live.
	LiveHeld bool
}

func (e *EpicDoneRefusedError) Error() string {
	return fmt.Sprintf("epic %q cannot be recorded done: %s", e.ID, e.Reason)
}

// RecordEpicDone returns the mutate that writes id's done record at at, on an
// epic with no bound file, condition or not (spec/1.5.0.md §5). It returns an
// *EpicNotFoundError for an id the graph does not hold, and an
// *EpicDoneRefusedError for a condition whose acceptance is empty and for an
// epic a task file found from start binds, whose status is derived.
func RecordEpicDone(id, evidence, start string, at time.Time) func(*model.EpicGraph) error {
	return func(g *model.EpicGraph) error {
		i := epicIndex(g, id)
		if i < 0 {
			return &EpicNotFoundError{ID: id}
		}
		e := &g.Epics[i]
		if e.Condition && strings.TrimSpace(e.Acceptance) == "" {
			return &EpicDoneRefusedError{ID: id, Reason: "it is a condition with an empty acceptance"}
		}
		bound, err := EpicBoundFiles(start)
		if err != nil {
			return err
		}
		if files := bound[id]; len(files) > 0 {
			return &EpicDoneRefusedError{ID: id, Reason: files[0] + " is bound to it, so its status is derived"}
		}
		if e.Condition {
			// A condition that switches epics on waits until none of its
			// direct dependencies is held from going live.
			states, err := DeriveEpicStates(g, bound)
			if err != nil {
				return err
			}
			var deps []string
			for _, d := range e.DependsOn {
				deps = append(deps, d.Names()...)
			}
			if held := liveHeldReason(g, deps, states); held != "" {
				return &EpicDoneRefusedError{ID: id, Reason: held, LiveHeld: true}
			}
		}
		e.Done = &model.EpicDone{At: at.UTC(), Evidence: evidence}
		return nil
	}
}

// UndoEpicDone returns the mutate that removes id's done record, or an
// *EpicNotFoundError for an id the graph does not hold.
func UndoEpicDone(id string) func(*model.EpicGraph) error {
	return func(g *model.EpicGraph) error {
		i := epicIndex(g, id)
		if i < 0 {
			return &EpicNotFoundError{ID: id}
		}
		g.Epics[i].Done = nil
		return nil
	}
}
