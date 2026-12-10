package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
	"github.com/funtimecoding/soil/pkg/linkace/response"
)

func (c *Client) CreateList(
	x context.Context,
	name string,
	description string,
) (*list.List, error) {
	var r response.List

	if e := c.basic.Post(
		x,
		"lists",
		map[string]any{
			"name":        name,
			"description": description,
			"visibility":  3,
		},
		&r,
	); e != nil {
		return nil, e
	}

	return list.New(r, c.host), nil
}
