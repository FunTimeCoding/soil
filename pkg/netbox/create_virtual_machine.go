package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) CreateVirtualMachine(
	x context.Context,
	name string,
	cl *cluster.Cluster,
) (*virtual_machine.Machine, error) {
	q := netbox.NewWritableVirtualMachineRequest(name)
	q.SetCluster(cl.Identifier)
	q.SetStatus(netbox.BULKVIRTUALMACHINEREQUESTSTATUS_ACTIVE)
	result, _, e := c.client.VirtualizationAPI.VirtualizationVirtualMachinesCreate(
		x,
	).WritableVirtualMachineRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return virtual_machine.New(result), nil
}
