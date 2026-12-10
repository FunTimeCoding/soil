package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/power_panel"
)

func (c *Client) PowerPanels(context.Context) ([]*power_panel.Panel, error) {
	return nil, c.Failure
}
