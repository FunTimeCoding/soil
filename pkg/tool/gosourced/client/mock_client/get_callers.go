package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
)

func (c *Client) GetCallers(
	_ context.Context,
	p *client.GetCallersParams,
) (client.Callers, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if p.Module != nil {
		c.Asked = append(c.Asked, *p.Module)
	}

	if c.Failure != nil {
		return client.Callers{}, c.Failure
	}

	return c.Callers, nil
}
