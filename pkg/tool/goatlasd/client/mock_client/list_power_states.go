package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"slices"
)

func (c *Client) ListPowerStates(context.Context) ([]client.PowerState, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	return slices.Clone(c.PowerStateList), nil
}
