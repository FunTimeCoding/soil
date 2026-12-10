package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) Services(context.Context) ([]*service.Service, error) {
	return nil, c.Failure
}
