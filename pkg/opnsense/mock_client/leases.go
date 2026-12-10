package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/lease"
)

func (c *Client) Leases(
	_ context.Context,
	_ string,
) ([]*lease.Lease, error) {
	return nil, c.Failure
}
