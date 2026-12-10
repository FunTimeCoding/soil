package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/system_number"
)

func (c *Client) SystemNumbers(context.Context) ([]*system_number.Number, error) {
	return nil, c.Failure
}
