package device_role

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.DeviceRole) *Role {
	return &Role{
		Identifier:     v.GetId(),
		Name:           v.GetName(),
		Slug:           v.GetSlug(),
		VirtualMachine: v.GetVmRole(),
		Raw:            v,
	}
}
