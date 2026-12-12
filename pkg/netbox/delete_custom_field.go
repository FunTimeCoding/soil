package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeleteCustomField(
	x context.Context,
	name string,
) error {
	v, e := c.CustomField(x, name)

	if e != nil {
		return e
	}

	_, f := c.client.ExtrasAPI.ExtrasCustomFieldsDestroy(
		x,
		v.Identifier,
	).Execute()

	return refusal.Classify(f)
}
