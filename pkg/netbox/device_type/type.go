package device_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Type struct {
	Identifier int64
	Model      string
	Slug       string
	Raw        *netbox.DeviceType
}
