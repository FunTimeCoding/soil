package sentry

import "github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"

func (c *Client) Organizations() ([]response.Organization, error) {
	return readAll[response.Organization](c.basic, "organizations", nil)
}
