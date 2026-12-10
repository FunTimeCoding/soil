package mock_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
)

func (c *Client) SetConfigurationContextWeight(
	x context.Context,
	name string,
	weight int32,
) (*configuration_context.Context, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v, e := c.ConfigurationContext(x, name)

	if e != nil {
		return nil, e
	}

	v.Weight = weight
	c.record("SetConfigurationContextWeight", name, fmt.Sprint(weight))

	return v, nil
}
