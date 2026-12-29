package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetConcernStatistic(x context.Context) (*client.ConcernStatistic, error) {
	r, e := c.client.GetConcernStatisticWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("get concern statistic", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
