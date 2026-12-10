package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/system_number"
)

func (c *Client) MustSystemNumbers(x context.Context) []*system_number.Number {
	result, e := c.SystemNumbers(x)
	errors.PanicOnError(e)

	return result
}
