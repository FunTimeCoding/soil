package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
)

func (c *Client) GatewayListeners(_ context.Context) ([]*gateway_listener.Listener, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return c.ListenerList, c.Failure
}
