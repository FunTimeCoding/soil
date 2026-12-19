package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
)

func (c *Client) Lease(
	_ context.Context,
	_ string,
	_ string,
) (*lease.Lease, error) {
	return c.lease, nil
}
