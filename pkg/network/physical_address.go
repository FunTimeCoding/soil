package network

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"net"
)

func PhysicalAddress(s string) net.HardwareAddr {
	result, e := net.ParseMAC(s)
	errors.Panic(e)

	return result
}
