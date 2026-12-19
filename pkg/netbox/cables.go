package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Cables(x context.Context) ([]*cable.Cable, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Cable, bool, error) {
			result, _, f := c.client.DcimAPI.DcimCablesList(x).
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

	return cable.NewSlice(rows), nil
}
