package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/power_feed"
)

func (c *Client) MustPowerFeeds(x context.Context) []*power_feed.Feed {
	result, e := c.PowerFeeds(x)
	errors.PanicOnError(e)

	return result
}
