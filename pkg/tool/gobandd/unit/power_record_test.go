package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/service_tester"
	"testing"
)

func TestShutdownToolNamesRecordedStatus(t *testing.T) {
	s := base.New(t, service_tester.WithNetbox())
	s.Alfa().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...,
	)
	assert.String(
		t,
		"off soft requested on alfa (was on); netbox status offline",
		s.Tools().MustCallTool(
			constant.Shutdown,
			map[string]any{constant.ForceParameter: true},
		),
	)
}

func TestShutdownToolNamesWhyNothingWasRecorded(t *testing.T) {
	s := base.New(t, service_tester.WithNetbox())
	s.Alfa().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...,
	)
	s.Netbox.Failure = unavailable.Format("netbox restarting")
	assert.String(
		t,
		"off soft requested on alfa (was on); netbox status not recorded: netbox unreachable",
		s.Tools().MustCallTool(
			constant.Shutdown,
			map[string]any{constant.ForceParameter: true},
		),
	)
}

func TestShutdownRouteCarriesRecordedStatus(t *testing.T) {
	s := base.New(t, service_tester.WithNetbox())
	s.Alfa().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...,
	)
	r, e := s.GeneratedClient().RequestPowerWithResponse(
		t.Context(),
		client.RequestPowerJSONRequestBody{
			Instance:  new("alfa"),
			Operation: client.PowerRequestOperationShutdown,
			Force:     new(true),
		},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 200, r.StatusCode())
	assert.String(t, "offline", *r.JSON200.RecordedStatus)
	assert.Nil(t, r.JSON200.RecordFailure)
}
