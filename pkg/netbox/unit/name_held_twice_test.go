package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/netbox"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/unit/held_twice_server"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"testing"
)

func TestDeviceNameHeldTwiceIsAmbiguous(t *testing.T) {
	s := held_twice_server.New("/api/dcim/devices/", constant.FixtureDevice)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	_, e := c.Device(t.Context(), "bravo")
	assert.True(t, ambiguous.Is(e))
	assert.String(t, "netbox holds more than one device named bravo", e.Error())
}

func TestVirtualMachineNameHeldTwiceIsAmbiguous(t *testing.T) {
	s := held_twice_server.New(
		"/api/virtualization/virtual-machines/",
		constant.FixtureVirtualMachine,
	)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	_, e := c.VirtualMachine(t.Context(), "alfa")
	assert.True(t, ambiguous.Is(e))
	assert.String(
		t,
		"netbox holds more than one virtual machine named alfa",
		e.Error(),
	)
}
