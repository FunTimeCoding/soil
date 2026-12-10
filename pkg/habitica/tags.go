package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/tag"
)

func (c *Client) Tags(x context.Context) ([]*tag.Tag, error) {
	var result []*tag.Tag
	e := c.basic.Get(x, "/tags", nil, &result)

	return result, e
}
