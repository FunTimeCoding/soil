package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/module_bay"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ModuleBays(x context.Context) ([]*module_bay.Bay, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ModuleBay, bool, error) {
			result, _, f := c.client.DcimAPI.DcimModuleBaysList(x).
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

	return module_bay.NewSlice(rows), nil
}
