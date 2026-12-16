package service

import (
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"slices"
)

func tenantDevices(
	v []*device.Device,
	tenants []string,
) []*device.Device {
	var result []*device.Device

	for _, d := range v {
		if slices.Contains(tenants, d.Tenant) {
			result = append(result, d)
		}
	}

	return result
}
