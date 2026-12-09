package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) ScreenSettings(
	context.Context,
) (*response.ScreenSettings, error) {
	return response.NewScreenSettings(), nil
}
