package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/rack_type"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) RackTypes(x context.Context) ([]*rack_type.Type, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.RackType, bool, error) {
			result, _, f := c.client.DcimAPI.DcimRackTypesList(x).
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

	return rack_type.NewSlice(rows), nil
}
