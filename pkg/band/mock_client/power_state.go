package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/response"
	"slices"
)

func (c *Client) PowerState(context.Context) (*response.PowerState, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.failure != nil {
		return nil, c.failure
	}

	result := response.NewPowerState()
	result.State = c.state
	result.Available = slices.Clone(c.available)

	return result, nil
}
