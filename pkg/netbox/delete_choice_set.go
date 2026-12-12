package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeleteChoiceSet(
	x context.Context,
	name string,
) error {
	v, e := c.ChoiceSet(x, name)

	if e != nil {
		return e
	}

	_, f := c.client.ExtrasAPI.ExtrasCustomFieldChoiceSetsDestroy(
		x,
		v.Identifier,
	).Execute()

	return refusal.Classify(f)
}
