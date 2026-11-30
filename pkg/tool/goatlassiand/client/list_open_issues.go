package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListOpenIssues(
	x context.Context,
	project string,
) ([]*client.JiraIssue, error) {
	params := &client.ListOpenIssuesParams{}

	if project != "" {
		params.Project = &project
	}

	r, e := c.client.ListOpenIssuesWithResponse(x, params)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("open issues", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
