package contact

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.Contact) *Contact {
	return &Contact{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
