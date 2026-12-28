package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/generated/client"
	"slices"
)

func (c *Client) GetLogFiles(context.Context) ([]client.LogFile, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	return slices.Clone(c.LogFiles), nil
}
