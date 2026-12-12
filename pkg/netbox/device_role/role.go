package device_role

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Role struct {
	Identifier     int64
	Name           string
	Slug           string
	VirtualMachine bool
	Raw            *netbox.DeviceRole
}
