package sentry

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) IssueByIdentifier(
	x context.Context,
	organization string,
	identifier string,
) (*response.Issue, error) {
	var result response.Issue

	if e := c.basic.Get(
		x,
		fmt.Sprintf("organizations/%s/issues/%s", organization, identifier),
		nil,
		&result,
	); e != nil {
		return nil, e
	}

	return &result, nil
}
