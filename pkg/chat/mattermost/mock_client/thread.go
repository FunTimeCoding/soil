package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Thread(
	_ context.Context,
	p *model.Post,
) ([]*post.Post, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.thread[p.Id], nil
}
