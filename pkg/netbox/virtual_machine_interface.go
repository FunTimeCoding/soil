package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineInterface(
	x context.Context,
	vm *virtual_machine.Machine,
	name string,
) (*network.Interface, error) {
	listed, _, e := c.client.VirtualizationAPI.VirtualizationInterfacesList(x).
		VirtualMachineId([]int64{vm.Identifier}).
		Name([]string{name}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		network.NewVirtualSlice(listed.Results),
		name,
		func(v *network.Interface) string { return v.Name },
		fmt.Sprintf(
			constant.ScopedKindFormat,
			constant.InterfaceKind,
			constant.VirtualMachineKind,
			vm.Name,
		),
	)
}
