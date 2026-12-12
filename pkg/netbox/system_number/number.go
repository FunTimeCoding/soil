package system_number

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Number struct {
	Identifier int64
	Name       string
	Raw        *netbox.ASN
}
