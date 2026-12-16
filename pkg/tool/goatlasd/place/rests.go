package place

import netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"

func (p *Place) Rests() bool {
	return p.Status != "" && p.Status != netboxConstant.DeviceActiveStatus
}
