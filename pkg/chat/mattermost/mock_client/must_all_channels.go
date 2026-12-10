package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustAllChannels(
	x context.Context,
	limit int,
	offset int,
) []*model.ChannelWithTeamData {
	result, e := c.AllChannels(x, limit, offset)
	errors.PanicOnError(e)

	return result
}
