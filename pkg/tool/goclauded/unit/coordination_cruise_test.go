package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestCruiseRoundTripsThroughRest(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	r, e := a.GeneratedClient.PostSessionCruiseWithResponse(
		a.Context,
		a.UUID,
		client.CruiseRequest{Grace: constant.CruiseEnabled},
	)
	assert.NoError(t, e)
	assert.Integer(t, 200, r.StatusCode())
	g, f := a.GeneratedClient.GetSessionCruiseWithResponse(a.Context, a.UUID)
	assert.NoError(t, f)
	assert.Integer(t, 15, g.JSON200.GraceMinutes)
	assert.False(t, g.JSON200.Default)
	assert.Integer(t, 0, g.JSON200.Woken)
}

func TestRestReportsDefaultCruise(t *testing.T) {
	s := base.New(t, base.WithChannelAlways())
	a := s.NewSession()
	a.Announce("working")
	g, e := a.GeneratedClient.GetSessionCruiseWithResponse(a.Context, a.UUID)
	assert.NoError(t, e)
	assert.Integer(t, 15, g.JSON200.GraceMinutes)
	assert.True(t, g.JSON200.Default)
}

func TestRestRefusesMinutes(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	r, e := a.GeneratedClient.PostSessionCruiseWithResponse(
		a.Context,
		a.UUID,
		client.CruiseRequest{Grace: "15"},
	)
	assert.NoError(t, e)
	assert.Integer(t, 400, r.StatusCode())
}

func TestCruiseToolSetsAndReadsOwnSession(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.Client.MustCallTool(
		constant.CruiseTool,
		map[string]any{constant.Grace: constant.CruiseEnabled},
	)
	assert.String(
		t,
		"cruise after 15m0s idle",
		a.Client.MustCallTool(constant.CruiseTool, map[string]any{}),
	)
}

func TestCruiseToolRefusesMinutes(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	answer := a.Client.MustCallToolError(
		constant.CruiseTool,
		map[string]any{constant.Grace: "20"},
	)
	assert.StringContains(t, "cruise is on or off", answer)
	assert.Count(t, 0, s.Reporter.Events())
}
