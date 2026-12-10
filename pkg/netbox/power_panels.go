package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/power_panel"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) PowerPanels(x context.Context) ([]*power_panel.Panel, error) {
	result, _, e := c.client.DcimAPI.DcimPowerPanelsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return power_panel.NewSlice(result.Results), nil
}
