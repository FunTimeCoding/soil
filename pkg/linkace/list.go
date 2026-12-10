package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/linkace/constant"
	"github.com/funtimecoding/soil/pkg/linkace/list"
)

func (c *Client) List(
	x context.Context,
	name string,
) (*list.List, error) {
	all, e := c.Lists(x)

	if e != nil {
		return nil, e
	}

	for _, l := range all {
		if l.Name == name {
			return l, nil
		}
	}

	return nil, not_found.New(constant.ListSubject, name)
}
