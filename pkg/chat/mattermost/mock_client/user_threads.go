package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) UserThreads(
	_ context.Context,
	_ *model.User,
	_ *model.Team,
	_ model.GetUserThreadsOpts,
) (*model.Threads, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return &model.Threads{}, nil
}
