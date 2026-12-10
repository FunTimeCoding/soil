package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/source_nat"
)

func (c *Client) SourceNatRules(
	_ context.Context,
	_ string,
) ([]*source_nat.Rule, error) {
	return nil, c.Failure
}
