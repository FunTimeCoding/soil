package host

import netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"

func (p *Host) Rests() bool {
	return p.Status != "" && p.Status != netboxConstant.DeviceActiveStatus
}
