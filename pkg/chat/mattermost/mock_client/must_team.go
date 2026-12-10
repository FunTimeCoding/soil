package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustTeam(
	x context.Context,
	name string,
) *model.Team {
	result, e := c.Team(x, name)
	errors.PanicOnError(e)

	return result
}
