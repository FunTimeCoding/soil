package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/power_feed"
)

func (c *Client) PowerFeeds(context.Context) ([]*power_feed.Feed, error) {
	return nil, c.Failure
}
