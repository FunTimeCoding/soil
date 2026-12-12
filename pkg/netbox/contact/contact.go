package contact

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Contact struct {
	Identifier int64
	Name       string
	Raw        *netbox.Contact
}
