package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustChannelByName(
	x context.Context,
	t *model.Team,
	name string,
) *model.Channel {
	result, e := c.ChannelByName(x, t, name)
	errors.PanicOnError(e)

	return result
}
