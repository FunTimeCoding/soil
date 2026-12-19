package internet_address_list

import (
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"net"
)

func (l List) Address(target net.IP) *internet_address.Address {
	for _, a := range l {
		if target.Equal(a.Address) {
			return a
		}
	}

	return nil
}
