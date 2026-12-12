package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ConfigurationContexts(x context.Context) ([]*configuration_context.Context, error) {
	result, _, e := c.client.ExtrasAPI.ExtrasConfigContextsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return configuration_context.NewSlice(result.Results), nil
}
