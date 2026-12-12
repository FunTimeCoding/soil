package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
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

	q := netbox.NewPatchedConfigContextRequest()
	q.SetData(payload)

	return c.updateConfigurationContext(x, v, q)
}
