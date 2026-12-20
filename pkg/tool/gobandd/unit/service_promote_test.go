package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/service_tester"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"testing"
)

func TestRunningHostRecordedOfflineIsPromoted(t *testing.T) {
	o := service_tester.Intent(t)
	o.Netbox.DeviceList = []*client.Device{
		{Name: "alfa", Status: new(gonetboxdConstant.StatusOffline)},
	}
	promoted, e := o.Service().Promote(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.True(t, promoted)
	assert.String(t, "active", *o.Netbox.Updated["alfa"].Status)
}

func TestRunningHostRecordedActiveIsLeftAlone(t *testing.T) {
	o := service_tester.Intent(t)
	o.Netbox.DeviceList = []*client.Device{
		{Name: "alfa", Status: new(gonetboxdConstant.StatusActive)},
	}
	promoted, e := o.Service().Promote(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.False(t, promoted)
	assert.Count(t, 0, o.Netbox.Updated)
}

func TestHostThatIsOffIsNeverPromoted(t *testing.T) {
	o := service_tester.Intent(t)
	o.Alfa().SetPower(bandConstant.PowerOffSoft, bandConstant.PowerRunning)
	o.Netbox.DeviceList = []*client.Device{
		{Name: "alfa", Status: new(gonetboxdConstant.StatusOffline)},
	}
	promoted, e := o.Service().Promote(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.False(t, promoted)
	assert.Count(t, 0, o.Netbox.Updated)
}

func TestHostNetboxDoesNotKnowIsNotFound(t *testing.T) {
	o := service_tester.Intent(t)
	o.Netbox.DeviceList = []*client.Device{{Name: "bravo"}}
	_, e := o.Service().Promote(t.Context(), "alfa")
	assert.True(t, not_found.Is(e))
	assert.Count(t, 0, o.Netbox.Updated)
}

func TestHostNetboxHoldsTwiceIsNeverPromoted(t *testing.T) {
	o := service_tester.Intent(t)
	o.Netbox.DeviceList = []*client.Device{
		{Name: "alfa", Status: new(gonetboxdConstant.StatusOffline)},
		{Name: "alfa", Status: new(gonetboxdConstant.StatusOffline)},
	}
	_, e := o.Service().Promote(t.Context(), "alfa")
	assert.True(t, ambiguous.Is(e))
	assert.Count(t, 0, o.Netbox.Updated)
}

func TestPromoteWithoutNetboxIsNotConfigured(t *testing.T) {
	o := service_tester.New(t)
	_, e := o.Service().Promote(t.Context(), "alfa")
	assert.True(t, not_configured.Is(e))
}
