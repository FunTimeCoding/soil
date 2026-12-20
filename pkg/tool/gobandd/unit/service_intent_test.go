package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"testing"
)

func TestShutdownRecordsHostOffline(t *testing.T) {
	o := service_tester.Intent(t)
	v := o.Service()
	c, e := v.Power(t.Context(), "alfa", constant.OperationShutdown, false)
	assert.FatalOnError(t, e)
	assert.String(t, "offline", *o.Netbox.Updated["alfa"].Status)
	assert.String(t, "offline", c.Recorded)
	assert.String(t, "", c.RecordFailure)
}

func TestStartRecordsHostActive(t *testing.T) {
	o := service_tester.Intent(t)
	v := o.Service()
	o.Alfa().SetPower(bandConstant.PowerOffSoft, bandConstant.PowerRunning)
	c, e := v.Power(t.Context(), "alfa", constant.OperationStart, false)
	assert.FatalOnError(t, e)
	assert.String(t, "active", *o.Netbox.Updated["alfa"].Status)
	assert.String(t, "active", c.Recorded)
}

func TestRefusedPowerRequestRecordsNothing(t *testing.T) {
	o := service_tester.Intent(t)
	v := o.Service()
	o.Alfa().SetPower(bandConstant.PowerRunning, service_tester.HardStates()...)
	_, e := v.Power(t.Context(), "alfa", constant.OperationShutdown, false)
	assert.Error(t, e)
	assert.Count(t, 0, o.Netbox.Updated)
}

func TestRebootRecordsNothing(t *testing.T) {
	o := service_tester.Intent(t)
	v := o.Service()
	c, e := v.Power(t.Context(), "alfa", constant.OperationReboot, false)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, o.Netbox.Updated)
	assert.String(t, "", c.Recorded)
	assert.String(t, "", c.RecordFailure)
}

func TestPowerActionWithoutSwitchRecordsNothing(t *testing.T) {
	o := service_tester.New(t)
	v := o.Service()
	o.Alfa().SetPower(
		bandConstant.PowerRunning,
		service_tester.RunningStates()...)
	c, e := v.Power(t.Context(), "alfa", constant.OperationShutdown, false)
	assert.FatalOnError(t, e)
	assert.Integers(t, []int{12}, o.Alfa().Requested())
	assert.String(t, "", c.Recorded)
	assert.String(t, "", c.RecordFailure)
}

func TestFailedRecordIsReportedAndNeverHoldsPowerBack(t *testing.T) {
	o := service_tester.Intent(t)
	v := o.Service()
	o.Netbox.Failure = errors.New("netbox answered nonsense")
	c, e := v.Power(t.Context(), "alfa", constant.OperationShutdown, false)
	assert.FatalOnError(t, e)
	assert.Integers(t, []int{12}, o.Alfa().Requested())
	assert.Count(t, 1, o.Reporter.Events())
	assert.String(t, "", c.Recorded)
	assert.String(t, "netbox update failed", c.RecordFailure)
}

func TestUnreachableNetboxIsNotReported(t *testing.T) {
	o := service_tester.Intent(t)
	v := o.Service()
	o.Netbox.Failure = unavailable.Format("netbox restarting")
	c, e := v.Power(t.Context(), "alfa", constant.OperationShutdown, false)
	assert.FatalOnError(t, e)
	assert.Integers(t, []int{12}, o.Alfa().Requested())
	assert.Count(t, 0, o.Reporter.Events())
	assert.String(t, "netbox unreachable", c.RecordFailure)
}

func TestDeviceMissingFromNetboxIsNamed(t *testing.T) {
	o := service_tester.Intent(t)
	v := o.Service()
	o.Netbox.Failure = not_found.New("device", "alfa")
	c, e := v.Power(t.Context(), "alfa", constant.OperationShutdown, false)
	assert.FatalOnError(t, e)
	assert.Integers(t, []int{12}, o.Alfa().Requested())
	assert.Count(t, 0, o.Reporter.Events())
	assert.String(t, "not in netbox", c.RecordFailure)
}

func TestDeviceHeldTwiceIsNamedAndNotWritten(t *testing.T) {
	o := service_tester.Intent(t)
	v := o.Service()
	o.Netbox.DeviceList = []*client.Device{{Name: "alfa"}, {Name: "alfa"}}
	c, e := v.Power(t.Context(), "alfa", constant.OperationShutdown, false)
	assert.FatalOnError(t, e)
	assert.Integers(t, []int{12}, o.Alfa().Requested())
	assert.Count(t, 0, o.Netbox.Updated)
	assert.Count(t, 0, o.Reporter.Events())
	assert.String(t, "netbox holds the name twice", c.RecordFailure)
}
