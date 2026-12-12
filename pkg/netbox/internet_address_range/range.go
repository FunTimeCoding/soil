package internet_address_range

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Range struct {
	Identifier int64
	Start      string
	End        string
	Status     string
	Raw        *netbox.IPRange
}
