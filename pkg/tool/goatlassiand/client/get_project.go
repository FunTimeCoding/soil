package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetProject(
	x context.Context,
	key string,
) (*client.JiraProject, error) {
	r, e := c.client.GetProjectWithResponse(x, key)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New(constant.Project, r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
