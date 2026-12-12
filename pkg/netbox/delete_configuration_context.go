package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeleteConfigurationContext(
	x context.Context,
	name string,
) error {
	v, e := c.ConfigurationContext(x, name)

	if e != nil {
		return e
	}

	_, f := c.client.ExtrasAPI.ExtrasConfigContextsDestroy(
		x,
		v.Identifier,
	).Execute()

	return refusal.Classify(f)
}
