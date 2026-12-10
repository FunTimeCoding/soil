package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) DeletePost(
	_ context.Context,
	p *model.Post,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if _, okay := c.post[p.Id]; !okay {
		return not_found.New(constant.MattermostPostField, p.Id)
	}

	delete(c.post, p.Id)

	return nil
}
