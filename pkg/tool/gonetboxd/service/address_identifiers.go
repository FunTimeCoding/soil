package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"net"
)

func addressIdentifiers(
	parent string,
	wanted []string,
	held []*internet_address.Address,
) ([]int64, error) {
	result := []int64{}

	for _, w := range wanted {
		address := net.ParseIP(w)

		if address == nil {
			parsed, _, e := net.ParseCIDR(w)

			if e != nil {
				return nil, validation.New(constant.ServiceAddressShape, w)
			}

			address = parsed
		}

		identifier, found := heldIdentifier(address, held)

		if !found {
			return nil, validation.New(constant.ServiceAddressHeld, parent, w)
		}

		result = append(result, identifier)
	}

	return result, nil
}
