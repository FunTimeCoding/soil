package module_type_profile

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Profile struct {
	Identifier int64
	Name       string
	Raw        *netbox.ModuleTypeProfile
}
