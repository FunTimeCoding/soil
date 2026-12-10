package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
)

func (c *Client) MustCustomFields(x context.Context) []*custom_field.Field {
	result, e := c.CustomFields(x)
	errors.PanicOnError(e)

	return result
}
