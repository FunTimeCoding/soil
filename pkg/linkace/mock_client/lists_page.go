package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
	"github.com/funtimecoding/soil/pkg/linkace/page"
)

func (c *Client) ListsPage(context.Context, int) (*page.Page[*list.List], error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return &page.Page[*list.List]{LastPage: 1}, nil
}
