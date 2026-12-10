package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) VirtualMachineAddresses(
	x context.Context,
	machine string,
) ([]*internet_address.Address, error) {
	result, _, e := c.client.IpamAPI.IpamIpAddressesList(x).VirtualMachine(
		[]string{machine},
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return internet_address.NewSlice(result.Results), nil
}
