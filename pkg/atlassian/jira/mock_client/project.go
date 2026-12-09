package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) Project(
	_ context.Context,
	key string,
) (*jira.Project, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	for _, p := range c.projects {
		if p.Key == key {
			return p, nil
		}
	}

	return nil, not_found.New("project", key)
}
