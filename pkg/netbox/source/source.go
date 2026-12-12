package source

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Source struct {
	Identifier int64
	Name       string
	Raw        *netbox.DataSource
}
