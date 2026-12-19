package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/power_panel"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) PowerPanels(x context.Context) ([]*power_panel.Panel, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.PowerPanel, bool, error) {
			result, _, f := c.client.DcimAPI.DcimPowerPanelsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return power_panel.NewSlice(rows), nil
}
