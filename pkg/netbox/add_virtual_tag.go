package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) AddVirtualTag(
	x context.Context,
	name string,
	tag string,
) (*virtual_machine.Machine, error) {
	_, e := c.Tag(x, tag)

	if e != nil {
		return nil, e
	}

	vm, f := c.VirtualMachine(x, name)

	if f != nil {
		return nil, f
	}

	vm.AddTag(tag)
	q := netbox.NewPatchedWritableVirtualMachineWithConfigContextRequest()
	q.SetName(vm.Name)
	tags, g := c.tagsNestedRequest(x, vm.Tags)

	if g != nil {
		return nil, g
	}

	q.SetTags(tags)
	result, _, h := c.client.VirtualizationAPI.VirtualizationVirtualMachinesPartialUpdate(
		x,
		vm.Identifier,
	).PatchedWritableVirtualMachineWithConfigContextRequest(*q).Execute()

	if h != nil {
		return nil, refusal.Classify(h)
	}

	return virtual_machine.New(result), nil
}
