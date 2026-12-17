package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustChannel(
	x context.Context,
	q *channel_query.Query,
) *model.Channel {
	result, e := c.Channel(x, q)
	errors.PanicOnError(e)

	return result
}
