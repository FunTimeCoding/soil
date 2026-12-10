package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/linkace/page"
)

func (c *Client) LinksByListPage(
	_ context.Context,
	_ int,
	_ int,
) (*page.Page[*link.Link], error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return &page.Page[*link.Link]{LastPage: 1}, nil
}
