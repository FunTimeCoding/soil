package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
	"maps"
	"net"
	"slices"
)

func (c *Client) PrefixAddresses(
	_ context.Context,
	prefix string,
) (internet_address_list.List, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	_, network, e := net.ParseCIDR(prefix)

	if e != nil {
		return nil, validation.New("prefix %s: not in CIDR notation", prefix)
	}

	result := internet_address_list.List{}

	for _, host := range slices.Sorted(maps.Keys(c.addresses)) {
		result = append(
			result,
			internet_address_list.List(c.addresses[host]).FilterSubnet(network)...,
		)
	}

	return result, nil
}
