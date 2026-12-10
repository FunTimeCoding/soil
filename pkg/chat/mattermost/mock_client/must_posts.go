package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
	"time"
)

func (c *Client) MustPosts(
	x context.Context,
	h *model.Channel,
	since time.Time,
) []*post.Post {
	result, e := c.Posts(x, h, since)
	errors.PanicOnError(e)

	return result
}
