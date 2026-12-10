package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustTeams(
	x context.Context,
	userIdentifier string,
) []*model.Team {
	result, e := c.Teams(x, userIdentifier)
	errors.PanicOnError(e)

	return result
}
