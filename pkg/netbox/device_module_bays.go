package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/module_bay"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceModuleBays(
	x context.Context,
	device string,
) ([]*module_bay.Bay, error) {
	console.Format("Name: %s\n", device)
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ModuleBay, bool, error) {
			result, _, f := c.client.DcimAPI.DcimModuleBaysList(x).Device(
				[]*string{&device},
			).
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
