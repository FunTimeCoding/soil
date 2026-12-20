package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/service"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/service_tester"
	"testing"
)

func TestShutdownAsksOperatingSystemByDefault(t *testing.T) {
	state, e := service.Decide(
		constant.OperationShutdown,
		false,
		service_tester.RunningStates(),
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 12, state)
}

func TestShutdownWithForceCutsPower(t *testing.T) {
	state, e := service.Decide(
		constant.OperationShutdown,
		true,
		service_tester.RunningStates(),
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 8, state)
}

func TestRebootAsksOperatingSystemByDefault(t *testing.T) {
	state, e := service.Decide(
		constant.OperationReboot,
		false,
		service_tester.RunningStates(),
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 14, state)
}

func TestRebootWithForcePowerCycles(t *testing.T) {
	state, e := service.Decide(
		constant.OperationReboot,
		true,
		service_tester.RunningStates(),
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 5, state)
}

func TestGracefulShutdownNeverFallsBackToCut(t *testing.T) {
	_, e := service.Decide(
		constant.OperationShutdown,
		false,
		service_tester.HardStates(),
	)
	assert.True(t, conflict.Is(e))
	assert.StringContains(t, "force cuts power instead", e.Error())
}

func TestGracefulRebootNeverFallsBackToCycle(t *testing.T) {
	_, e := service.Decide(
		constant.OperationReboot,
		false,
		service_tester.HardStates(),
	)
	assert.True(t, conflict.Is(e))
}

func TestGracefulShutdownOfMachineThatIsOffDoesNotBlameLMS(t *testing.T) {
	_, e := service.Decide(
		constant.OperationShutdown,
		false,
		[]int{bandConstant.PowerRunning},
	)
	assert.True(t, conflict.Is(e))
	assert.String(
		t,
		"off soft graceful not offered in the current power state",
		e.Error(),
	)
}

func TestGracefulRebootOfMachineThatIsOffDoesNotBlameLMS(t *testing.T) {
	_, e := service.Decide(
		constant.OperationReboot,
		false,
		[]int{bandConstant.PowerRunning},
	)
	assert.True(t, conflict.Is(e))
	assert.String(
		t,
		"reset graceful not offered in the current power state",
		e.Error(),
	)
}

func TestStartIsRefusedWhileMachineRuns(t *testing.T) {
	_, e := service.Decide(
		constant.OperationStart,
		false,
		service_tester.RunningStates(),
	)
	assert.True(t, conflict.Is(e))
}

func TestStartPowersOnMachineThatIsOff(t *testing.T) {
	state, e := service.Decide(
		constant.OperationStart,
		false,
		[]int{bandConstant.PowerRunning},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, state)
}

func TestUnknownOperationIsCallersMistake(t *testing.T) {
	_, e := service.Decide("hibernate", false, service_tester.RunningStates())
	assert.True(t, validation.Is(e))
}
