package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) ScreenService(
	context.Context,
) (*response.ScreenService, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	result := response.NewScreenService()
	result.EnabledState = c.screenService

	return result, nil
}
