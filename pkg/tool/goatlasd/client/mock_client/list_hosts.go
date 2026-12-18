package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
)

func (c *Client) ListHosts(context.Context) ([]client.Host, error) {
	return c.HostList, c.Failure
}
