package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) UserThreads(
	x context.Context,
	u *model.User,
	t *model.Team,
	o model.GetUserThreadsOpts,
) (*model.Threads, error) {
	result, r, e := c.client.GetUserThreads(x, u.Id, t.Id, o)

	return result, wrapError(r, e)
}
