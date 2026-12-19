package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Platforms(x context.Context) ([]*platform.Platform, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Platform, bool, error) {
			result, _, f := c.client.DcimAPI.DcimPlatformsList(x).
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

	return platform.NewSlice(rows), nil
}
