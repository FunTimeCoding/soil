package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/response"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
)

func (c *Client) CreateTag(
	x context.Context,
	name string,
) (*tag.Tag, error) {
	var r response.Tag

	if e := c.basic.Post(
		x,
		"tags",
		map[string]any{"name": name, "visibility": 3},
		&r,
	); e != nil {
		return nil, e
	}

	return tag.New(r, c.host), nil
}
