package device_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.DeviceType) *Type {
	return &Type{
		Identifier: v.GetId(),
		Model:      v.GetModel(),
		Slug:       v.GetSlug(),
		Raw:        v,
	}
}
