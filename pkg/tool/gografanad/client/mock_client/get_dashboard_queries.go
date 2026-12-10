package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/client"
)

func (c *Client) GetDashboardQueries(
	_ context.Context,
	identifier string,
) ([]client.PanelQuery, error) {
	c.Asked = append(c.Asked, identifier)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return []client.PanelQuery{}, nil
}
