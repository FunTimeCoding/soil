package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/source"
)

func (c *Client) Sources(context.Context) ([]*source.Source, error) {
	return nil, c.Failure
}
