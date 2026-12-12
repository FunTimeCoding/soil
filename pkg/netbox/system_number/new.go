package system_number

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.ASN) *Number {
	return &Number{Identifier: v.GetId(), Name: v.GetDisplay(), Raw: v}
}
