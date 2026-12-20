package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/service_tester"
	"testing"
)

func TestRefusedPowerRequestSendsNothingToEngine(t *testing.T) {
	s := base.New(t)
	s.Alfa().SetPower(bandConstant.PowerRunning, service_tester.HardStates()...)
	r, e := s.GeneratedClient().RequestPowerWithResponse(
		t.Context(),
		client.RequestPowerJSONRequestBody{
			Instance:  new("alfa"),
			Operation: client.PowerRequestOperationShutdown,
		},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 409, r.StatusCode())
	assert.StringContains(t, "off soft graceful not offered", r.JSON409.Error)
	assert.Count(t, 0, s.Alfa().Requested())
}

func TestGracefulShutdownRequestsOffSoftGraceful(t *testing.T) {
	s := base.New(t)
	s.Alfa().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...)
	r, e := s.GeneratedClient().RequestPowerWithResponse(
		t.Context(),
		client.RequestPowerJSONRequestBody{
			Instance:  new("alfa"),
			Operation: client.PowerRequestOperationShutdown,
		},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 200, r.StatusCode())
	assert.String(t, "off soft graceful", r.JSON200.Requested)
	assert.String(t, "on", r.JSON200.Power)
	assert.Integers(t, []int{12}, s.Alfa().Requested())
}

func TestForcedRebootRequestsPowerCycle(t *testing.T) {
	s := base.New(t, service_tester.WithInstances("alfa", "bravo"))
	s.Alfa().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...)
	r, e := s.GeneratedClient().RequestPowerWithResponse(
		t.Context(),
		client.RequestPowerJSONRequestBody{
			Instance:  new("alfa"),
			Operation: client.PowerRequestOperationReboot,
			Force:     new(true),
		},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 200, r.StatusCode())
	assert.Integers(t, []int{5}, s.Alfa().Requested())
	assert.Count(t, 0, s.Bravo().Requested())
}

func TestPowerWithoutInstanceIsRefusedWhileTwoAreConfigured(t *testing.T) {
	s := base.New(t, service_tester.WithInstances("alfa", "bravo"))
	s.Alfa().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...)
	s.Bravo().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...)
	r, e := s.GeneratedClient().RequestPowerWithResponse(
		t.Context(),
		client.RequestPowerJSONRequestBody{
			Operation: client.PowerRequestOperationReboot,
		},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 400, r.StatusCode())
	assert.Count(t, 0, s.Alfa().Requested())
	assert.Count(t, 0, s.Bravo().Requested())
}
