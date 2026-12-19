package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/power_feed"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) PowerFeeds(x context.Context) ([]*power_feed.Feed, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.PowerFeed, bool, error) {
			result, _, f := c.client.DcimAPI.DcimPowerFeedsList(x).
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

	return power_feed.NewSlice(rows), nil
}
