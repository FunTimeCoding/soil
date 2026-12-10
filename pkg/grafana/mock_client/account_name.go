package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
)

func (c *Client) AccountName(context.Context) (string, error) {
	if e := c.failures.Caller(); e != nil {
		return "", e
	}

	return constant.FixtureAccount, nil
}
