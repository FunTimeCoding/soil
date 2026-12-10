package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) MustTeams(
	x context.Context,
	organization string,
) []response.Team {
	result, e := c.Teams(x, organization)
	errors.PanicOnError(e)

	return result
}
