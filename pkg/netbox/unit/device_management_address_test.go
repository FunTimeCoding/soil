package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"testing"
)

func TestDeviceReadsManagementAddress(t *testing.T) {
	d := netbox.NewDeviceWithDefaults()
	d.SetName("alfa")
	d.SetOobIp(
		*netbox.NewBriefIPAddress(
			"192.0.2.18/24",
			"192.0.2.18/24",
			netbox.BriefIPAddressFamily{},
			1,
			nil,
			"",
		),
	)
	assert.String(t, "192.0.2.18/24", device.New(d).ManagementAddress)
}

func TestDeviceMissingManagementAddressReadsEmpty(t *testing.T) {
	d := netbox.NewDeviceWithDefaults()
	d.SetName("bravo")
	assert.String(t, "", device.New(d).ManagementAddress)
}

func TestInterfaceReadsManagementOnly(t *testing.T) {
	i := netbox.NewInterfaceWithDefaults()
	i.SetName("amt")
	i.SetMgmtOnly(true)
	assert.True(t, network.New(i).ManagementOnly)
}
