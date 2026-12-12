package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) CreateCustomField(
	_ context.Context,
	body client.CreateCustomFieldRequest,
) (client.CustomField, error) {
	if c.Failure != nil {
		return client.CustomField{}, c.Failure
	}

	c.CreatedFields = append(c.CreatedFields, body)

	return client.CustomField{}, nil
}
