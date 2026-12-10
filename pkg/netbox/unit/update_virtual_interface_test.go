package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/fixture"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"github.com/funtimecoding/soil/pkg/network"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"testing"
)

func TestUpdateVirtualInterfaceSetsPrimaryAddress(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	_, e := c.UpdateVirtualInterface(
		t.Context(),
		netbox_tester.Alfa(),
		"ens3",
		network.PhysicalAddress(constant.FixturePhysicalAddress),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, r.Unmatched)
	assert.String(t, "set", r.Primary)
}

func TestUpdateVirtualInterfaceAssignsToVirtualInterface(t *testing.T) {
	r := fixture.NewRecorder()
	s := fixture.NewServer(r)
	defer s.Close()
	c := netbox.New(
		locator.New("netbox.example.org"),
		"token",
		netbox.WithServer(s.URL),
	)
	defer c.Close()
	_, e := c.UpdateVirtualInterface(
		t.Context(),
		netbox_tester.Alfa(),
		"ens3",
		network.PhysicalAddress(constant.FixturePhysicalAddress),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "virtualization.vminterface", r.Assigned)
}
