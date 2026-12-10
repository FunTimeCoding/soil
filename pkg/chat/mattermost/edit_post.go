package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) EditPost(
	x context.Context,
	p *model.Post,
	message string,
) (*model.Post, error) {
	result, r, e := c.client.PatchPost(
		x,
		p.Id,
		&model.PostPatch{Message: &message},
	)
	f := wrapError(r, e)

	if not_found.Is(f) {
		return nil, not_found.New(constant.MattermostPostField, p.Id)
	}

	return result, f
}
