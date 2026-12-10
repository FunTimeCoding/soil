package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
)

func (c *Client) Enrich(
	_ context.Context,
	_ []*post.Post,
) error {
	return c.Failure
}
