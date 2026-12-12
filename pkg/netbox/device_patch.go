package netbox

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func devicePatch(d *device.Device) *netbox.PatchedWritableDeviceRequest {
	result := netbox.NewPatchedWritableDeviceRequest()
	result.SetName(d.Name)

	if v := d.Raw.Role.GetId(); v != 0 {
		result.SetRole(v)
	}

	if v := d.Raw.DeviceType.GetId(); v != 0 {
		result.SetDeviceType(v)
	}

	if v := d.Raw.Site.GetId(); v != 0 {
		result.SetSite(v)
	}

	if v := d.Raw.PrimaryIp4.Get().GetId(); v != 0 {
		result.SetPrimaryIp4(v)
	}

	if v := d.Raw.PrimaryIp6.Get().GetId(); v != 0 {
		result.SetPrimaryIp6(v)
	}

	if s := d.Raw.GetSerial(); s == "" && d.Serial != "" {
		result.SetSerial(d.Serial)
	} else if s != "" && d.Serial == "" {
		errors.Warning("not unsetting serial %s %s\n", d.Name, s)
	} else if s != "" && d.Serial != "" && s != d.Serial {
		result.SetSerial(d.Serial)
	}

	return result
}
