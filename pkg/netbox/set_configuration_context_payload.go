package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_request"
)

func (c *Client) SetConfigurationContextPayload(
	x context.Context,
	name string,
	payload map[string]any,
) (*configuration_context.Context, error) {
	v, e := c.ConfigurationContext(x, name)

	if e != nil {
		return nil, e
	}

	q := configuration_request.New()
	q.Payload = &payload

	return c.updateConfigurationContext(x, v, q)
}
