package netbox

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"net"
	"strings"
)

func parseAddress(address string) (net.IP, error) {
	bare, _, _ := strings.Cut(address, "/")
	result := net.ParseIP(bare)

	if result == nil {
		return nil, validation.New("address %s is not an IP address", address)
	}

	return result, nil
}
