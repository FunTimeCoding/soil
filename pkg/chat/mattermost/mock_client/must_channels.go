package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustChannels(
	x context.Context,
	t *model.Team,
	u *model.User,
) []*model.Channel {
	result, e := c.Channels(x, t, u)
	errors.PanicOnError(e)

	return result
}
