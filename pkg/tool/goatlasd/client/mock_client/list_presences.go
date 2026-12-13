package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"slices"
)

func (c *Client) ListPresences(context.Context) ([]client.Presence, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	return slices.Clone(c.PresenceList), nil
}
