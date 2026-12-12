package module_type_profile

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.ModuleTypeProfile) *Profile {
	return &Profile{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
