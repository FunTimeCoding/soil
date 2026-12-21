package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/base"
	"testing"
)

func TestMachineDetailToolCarriesStartOnBootAndNetworkDevices(t *testing.T) {
	s := base.New(t)
	s.AddConfiguredMachine()
	result := s.Tools().MustCallTool(
		constant.GetMachine,
		map[string]any{"identifier": constant.FixtureMachine, "node": "alfa"},
	)
	assert.StringContains(t, `"auto_start": true`, result)
	assert.StringContains(t, `"hardware_address": "02:00:00:00:00:01"`, result)
}

func TestMachineDetailRouteCarriesStartOnBootAndNetworkDevices(t *testing.T) {
	s := base.New(t)
	s.AddConfiguredMachine()
	d, e := s.ProxmoxClient().GetMachine(
		t.Context(),
		constant.FixtureMachine,
		&client.GetMachineParams{Instance: new("alfa"), Node: new("alfa")},
	)
	assert.NoError(t, e)
	assert.Boolean(t, true, *d.AutoStart)
	assert.Integer(t, 1, len(*d.NetworkDevices))
	assert.String(
		t,
		"02:00:00:00:00:01",
		*(*d.NetworkDevices)[0].HardwareAddress,
	)
}
