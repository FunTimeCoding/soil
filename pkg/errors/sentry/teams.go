package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Teams(
	x context.Context,
	organization string,
) ([]response.Team, error) {
	return readAll[response.Team](
		x,
		c.basic,
		fmt.Sprintf("organizations/%s/teams", organization),
		nil,
	)
}
