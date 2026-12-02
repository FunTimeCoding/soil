package sentry

import "github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"

func (c *Client) Projects() ([]response.Project, error) {
	return readAll[response.Project](c.basic, "projects", nil)
}
