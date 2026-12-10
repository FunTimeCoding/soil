package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) Project(
	x context.Context,
	organization string,
	projectSlug string,
) (*response.Project, error) {
	var result response.Project

	if e := c.basic.Get(
		x,
		fmt.Sprintf("projects/%s/%s", organization, projectSlug),
		nil,
		&result,
	); e != nil {
		return nil, e
	}

	return &result, nil
}
