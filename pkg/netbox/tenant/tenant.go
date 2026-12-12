package tenant

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Tenant struct {
	Identifier int64
	Group      string
	Name       string
	Slug       string
	Raw        *netbox.Tenant
}
