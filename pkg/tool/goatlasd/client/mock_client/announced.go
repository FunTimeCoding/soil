package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"slices"
)

func (c *Client) Announced() []client.PowerState {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.announced)
}
