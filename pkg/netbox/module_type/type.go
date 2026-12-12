package module_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Type struct {
	Identifier int64
	Model      string
	Raw        *netbox.ModuleType
}
