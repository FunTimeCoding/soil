package service

import (
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"net"
)

func heldIdentifier(
	address net.IP,
	held []*internet_address.Address,
) (int64, bool) {
	for _, h := range held {
		if h.Address.Equal(address) {
			return h.Identifier, true
		}
	}

	return 0, false
}
