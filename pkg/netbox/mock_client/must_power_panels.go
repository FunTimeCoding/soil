package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/power_panel"
)

func (c *Client) MustPowerPanels(x context.Context) []*power_panel.Panel {
	result, e := c.PowerPanels(x)
	errors.PanicOnError(e)

	return result
}
