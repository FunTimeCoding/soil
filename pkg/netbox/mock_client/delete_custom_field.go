package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"slices"
)

func (c *Client) DeleteCustomField(
	x context.Context,
	name string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	before := len(c.fields)
	c.fields = slices.DeleteFunc(
		c.fields,
		func(x *custom_field.Field) bool { return x.Name == name },
	)

	if len(c.fields) == before {
		return not_found.New(constant.CustomFieldKind, name)
	}

	c.record("DeleteCustomField", name)

	return nil
}
