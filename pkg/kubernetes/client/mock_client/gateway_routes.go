package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_route"
)

func (c *Client) GatewayRoutes(_ context.Context) ([]*gateway_route.Route, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return c.RouteList, c.Failure
}
