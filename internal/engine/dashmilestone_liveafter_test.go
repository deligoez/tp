package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/deligoez/tp/internal/model"
)

// A done member that its live_after target holds from going live does not
// count as done toward its gate: the gate is red, so the count says so.
func TestMilestoneStates_ALiveHeldMemberIsNotCountedDone(t *testing.T) {
	g := liveAfterGraph(model.EpicLiveEdge{ID: "t", Why: "f goes live with t's text"})
	g.Gates = map[string]model.EpicGate{"A": {Members: []string{"f"}}}
	g.Epics[1].Done = &model.EpicDone{At: time.Now(), Evidence: "built"}
	states, err := DeriveEpicStates(g, nil)
	require.NoError(t, err)

	got := MilestoneStates(g, states, nil)
	require.Len(t, got, 1)
	assert.Equal(t, 0, got[0].MembersDone, "f is done but not live")
	assert.Equal(t, 1, got[0].Members)
}
