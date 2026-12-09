package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
)

func (c *Client) GetProject(
	_ context.Context,
	key string,
) (*client.JiraProject, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	for _, p := range c.Projects {
		if p.Key == key {
			return p, nil
		}
	}

	return nil, not_found.New(constant.Project, key)
}
