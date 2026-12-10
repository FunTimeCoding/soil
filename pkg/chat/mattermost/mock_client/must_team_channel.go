package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustTeamChannel(
	x context.Context,
	name string,
) *model.Channel {
	result, e := c.TeamChannel(x, name)
	errors.PanicOnError(e)

	return result
}
