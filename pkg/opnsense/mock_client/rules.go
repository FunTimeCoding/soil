package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/rule"
)

func (c *Client) Rules(
	_ context.Context,
	_ string,
) ([]*rule.Rule, error) {
	return nil, c.Failure
}
