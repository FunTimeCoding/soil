package sentry

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Teams(organization string) ([]response.Team, error) {
	return readAll[response.Team](
		c.basic,
		fmt.Sprintf("organizations/%s/teams", organization),
		nil,
	)
}
