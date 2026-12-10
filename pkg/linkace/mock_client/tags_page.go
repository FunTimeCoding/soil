package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
)

func (c *Client) TagsPage(context.Context, int) (*page.Page[*tag.Tag], error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return &page.Page[*tag.Tag]{LastPage: 1}, nil
}
