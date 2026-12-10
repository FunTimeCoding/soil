package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
)

func (c *Client) CustomFields(context.Context) ([]*custom_field.Field, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.fields, nil
}
