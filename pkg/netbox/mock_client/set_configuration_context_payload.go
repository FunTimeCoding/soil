package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
)

func (c *Client) SetConfigurationContextPayload(
	x context.Context,
	name string,
	payload map[string]any,
) (*configuration_context.Context, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v, e := c.ConfigurationContext(x, name)

	if e != nil {
		return nil, e
	}

	v.Payload = payload
	c.record("SetConfigurationContextPayload", name)

	return v, nil
}
