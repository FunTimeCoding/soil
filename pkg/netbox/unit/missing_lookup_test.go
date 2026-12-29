package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"github.com/funtimecoding/soil/pkg/network"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestMissingDeviceIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"count":0,"results":[]}`),
	)
	_, e := netbox_tester.New(t, s.URL).Device(t.Context(), "alfa")
	assert.True(t, not_found.Is(e))
	assert.String(t, "alfa", s.Last().URL.Query().Get(constant.NameField))
}

func TestMissingInterfaceIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"count":0,"results":[]}`),
	)
	d := netbox.NewDeviceWithDefaults()
	d.SetId(7)
	d.SetName("alfa")
	_, e := netbox_tester.New(t, s.URL).DeviceInterface(
		t.Context(),
		device.New(d),
		"bravo",
	)
	assert.True(t, not_found.Is(e))
	assert.String(t, "7", s.Last().URL.Query().Get("device_id"))
}

func TestMissingPhysicalAddressIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"count":0,"results":[]}`),
	)
	_, e := netbox_tester.New(t, s.URL).PhysicalAddress(
		t.Context(),
		network.PhysicalAddress("00:00:00:00:00:0a"),
	)
	assert.True(t, not_found.Is(e))
}
