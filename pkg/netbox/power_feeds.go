package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/power_feed"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) PowerFeeds(x context.Context) ([]*power_feed.Feed, error) {
	result, _, e := c.client.DcimAPI.DcimPowerFeedsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return power_feed.NewSlice(result.Results), nil
}
