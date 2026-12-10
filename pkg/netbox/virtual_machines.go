package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachines(x context.Context) ([]*virtual_machine.Machine, error) {
	result, _, e := c.client.VirtualizationAPI.VirtualizationVirtualMachinesList(
		x,
	).Limit(constant.PageLimit).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return virtual_machine.NewSlice(result.Results), nil
}
