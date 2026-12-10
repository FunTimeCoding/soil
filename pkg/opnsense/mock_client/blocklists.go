package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/blocklist"
)

func (c *Client) Blocklists(
	_ context.Context,
	_ string,
) ([]*blocklist.Blocklist, error) {
	return nil, c.Failure
}
