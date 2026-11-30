package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
)

func (c *Client) ListFavoritePages(
	_ context.Context,
) ([]*client.ConfluencePage, error) {
	return nil, c.Failure
}
