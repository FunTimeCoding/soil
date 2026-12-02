package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
)

func (c *Client) TableSizes(
	_ context.Context,
	_ *client.TableSizesParams,
) (*client.QueryResult, error) {
	return c.answer()
}
