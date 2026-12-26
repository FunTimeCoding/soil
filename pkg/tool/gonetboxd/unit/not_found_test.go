package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/base"
	"net/http"
	"testing"
)

func TestListedRoleCarriesVirtualMachineFlag(t *testing.T) {
	s := base.New(t)
	s.Source.SeedVirtualMachineRole("golf")
	response, e := s.GeneratedClient().ListDeviceRolesWithResponse(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, *response.JSON200)
	assert.True(t, (*response.JSON200)[0].VirtualMachine)
}

func TestMissingDeviceIsNotFoundWithoutSentry(t *testing.T) {
	s := base.New(t)
	response, e := s.GeneratedClient().GetDeviceWithResponse(
		t.Context(),
		"alfa",
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, response.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestMissingVirtualMachineIsNotFoundWithoutSentry(t *testing.T) {
	s := base.New(t)
	response, e := s.GeneratedClient().GetVirtualMachineWithResponse(
		t.Context(),
		"alfa",
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, response.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestUpdateMissingVirtualMachineIsNotFound(t *testing.T) {
	s := base.New(t)
	response, e := s.GeneratedClient().UpdateVirtualMachineWithResponse(
		t.Context(),
		"alfa",
		client.UpdateVirtualMachineRequest{Role: new("bravo")},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, response.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestInterfacesOfMissingDeviceAreNotFound(t *testing.T) {
	s := base.New(t)
	response, e := s.GeneratedClient().ListInterfacesWithResponse(
		t.Context(),
		"alfa",
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, response.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestTunnelTerminationOnMissingDeviceIsNotFound(t *testing.T) {
	s := base.New(t)
	response, e := s.GeneratedClient().CreateDeviceTunnelTerminationWithResponse(
		t.Context(),
		"alfa",
		client.CreateTunnelTerminationRequest{
			Interface: "bravo",
			Role:      "peer",
			Tunnel:    "charlie",
		},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, response.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestLabelOfMissingDeviceIsNotFound(t *testing.T) {
	s := base.New(t)
	response, e := s.GeneratedClient().RemoveDeviceLabelWithResponse(
		t.Context(),
		"alfa",
		"bravo",
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, response.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestVirtualMachineTagOnMissingMachineIsNotFound(t *testing.T) {
	s := base.New(t)
	response, e := s.GeneratedClient().AddVirtualTagWithResponse(
		t.Context(),
		"alfa",
		"bravo",
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, response.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}
