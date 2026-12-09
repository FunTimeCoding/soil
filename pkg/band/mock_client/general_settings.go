package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) GeneralSettings(
	context.Context,
) (*response.GeneralSettings, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.failure != nil {
		return nil, c.failure
	}

	return response.NewGeneralSettings(), nil
}
