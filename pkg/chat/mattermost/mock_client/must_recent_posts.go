package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustRecentPosts(
	x context.Context,
	h *model.Channel,
	limit int,
) []*post.Post {
	result, e := c.RecentPosts(x, h, limit)
	errors.PanicOnError(e)

	return result
}
