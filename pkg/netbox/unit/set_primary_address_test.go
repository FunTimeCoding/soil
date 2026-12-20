package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/fixture"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"testing"
)

func TestSetDevicePrimaryAddressRefusesMalformedAddress(t *testing.T) {
	s := fixture.NewServer(fixture.NewRecorder())
	defer s.Close()
	_, e := netbox_tester.New(t, s.URL).
		SetDevicePrimaryAddress(t.Context(), "alfa", "not-an-address")
	assert.True(t, validation.Is(e))
}

func TestSetDeviceManagementAddressRefusesMalformedAddress(t *testing.T) {
	s := fixture.NewServer(fixture.NewRecorder())
	defer s.Close()
	_, e := netbox_tester.New(t, s.URL).
		SetDeviceManagementAddress(t.Context(), "alfa", "not-an-address")
	assert.True(t, validation.Is(e))
}

func TestSetVirtualMachinePrimaryAddressRefusesMalformedAddress(t *testing.T) {
	s := fixture.NewServer(fixture.NewRecorder())
	defer s.Close()
	_, e := netbox_tester.New(t, s.URL).
		SetVirtualMachinePrimaryAddress(t.Context(), "alfa", "not-an-address")
	assert.True(t, validation.Is(e))
}
