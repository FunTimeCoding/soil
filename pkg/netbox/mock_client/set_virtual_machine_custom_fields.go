package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"maps"
)

func (c *Client) SetVirtualMachineCustomFields(
	x context.Context,
	name string,
	fields map[string]any,
) (*virtual_machine.Machine, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	if m.CustomFields == nil {
		m.CustomFields = map[string]any{}
	}

	maps.Copy(m.CustomFields, fields)
	c.record("SetVirtualMachineCustomFields", name)

	return m, nil
}
