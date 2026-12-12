package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) updateConfigurationContext(
	x context.Context,
	v *configuration_context.Context,
	q *netbox.PatchedConfigContextRequest,
) (*configuration_context.Context, error) {
	result, _, e := c.client.ExtrasAPI.ExtrasConfigContextsPartialUpdate(
		x,
		v.Identifier,
	).PatchedConfigContextRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return configuration_context.New(result), nil
}
