package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/host"
)

func (c *Client) Hosts(
	_ context.Context,
	_ string,
) ([]*host.Host, error) {
	return nil, c.Failure
}
