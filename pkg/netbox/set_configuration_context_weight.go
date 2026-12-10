package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_request"
)

func (c *Client) SetConfigurationContextWeight(
	x context.Context,
	name string,
	weight int32,
) (*configuration_context.Context, error) {
	v, e := c.ConfigurationContext(x, name)

	if e != nil {
		return nil, e
	}

	q := configuration_request.New()
	q.Weight = &weight

	return c.updateConfigurationContext(x, v, q)
}
