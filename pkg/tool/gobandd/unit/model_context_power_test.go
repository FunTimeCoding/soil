package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/service_tester"
	"testing"
)

func TestShutdownToolRefusesWithoutSendingAnything(t *testing.T) {
	s := base.New(t, service_tester.WithInstances("alfa", "bravo"))
	s.Alfa().SetPower(bandConstant.PowerRunning, service_tester.HardStates()...)
	c := s.Tools()
	c.MustCallTool(
		inventoryConstant.UseInstance,
		map[string]any{inventoryConstant.InstanceParameter: "alfa"},
	)
	assert.StringContains(
		t,
		"off soft graceful not offered",
		c.MustCallToolError(constant.Shutdown, nil),
	)
	assert.Count(t, 0, s.Alfa().Requested())
}

func TestShutdownToolWithForceCutsPower(t *testing.T) {
	s := base.New(t, service_tester.WithInstances("alfa", "bravo"))
	s.Alfa().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...)
	c := s.Tools()
	c.MustCallTool(
		inventoryConstant.UseInstance,
		map[string]any{inventoryConstant.InstanceParameter: "alfa"},
	)
	assert.String(
		t,
		"off soft requested on alfa (was on)",
		c.MustCallTool(
			constant.Shutdown,
			map[string]any{constant.ForceParameter: true},
		),
	)
	assert.Integers(t, []int{8}, s.Alfa().Requested())
}
