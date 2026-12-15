package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetHistoryTop(
	_ context.Context,
	p *client.GetHistoryTopParams,
) ([]client.HistoryTop, error) {
	c.TopAsked = append(c.TopAsked, *p)

	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return c.Tops, nil
}
