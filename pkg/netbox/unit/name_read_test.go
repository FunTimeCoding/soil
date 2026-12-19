package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/fixture"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"testing"
)

func TestDeviceRoleReadsNamedRow(t *testing.T) {
	s := fixture.NewServer(fixture.NewRecorder())
	defer s.Close()
	r, e := netbox_tester.New(t, s.URL).DeviceRole(t.Context(), "oscar")
	assert.FatalOnError(t, e)
	assert.Integer(t, 10, int(r.Identifier))
}

func TestDeviceRoleRefusesRowWithOtherName(t *testing.T) {
	s := fixture.NewServer(fixture.NewRecorder())
	defer s.Close()
	_, e := netbox_tester.New(t, s.URL).DeviceRole(t.Context(), "papa")
	assert.True(t, not_found.Is(e))
}

func TestDeviceInterfaceReadsWithinDevice(t *testing.T) {
	s := fixture.NewServer(fixture.NewRecorder())
	defer s.Close()
	c := netbox_tester.New(t, s.URL)
	d, e := c.Device(t.Context(), "bravo")
	assert.FatalOnError(t, e)
	i, f := c.DeviceInterface(t.Context(), d, "lima")
	assert.FatalOnError(t, f)
	assert.Integer(t, 8, int(i.Identifier))
}
