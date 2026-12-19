package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/front_port"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) FrontPorts(x context.Context) ([]*front_port.Port, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.FrontPort, bool, error) {
			result, _, f := c.client.DcimAPI.DcimFrontPortsList(x).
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

	return front_port.NewSlice(rows), nil
}
