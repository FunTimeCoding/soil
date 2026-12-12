package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) CreateService(
	_ context.Context,
	body client.CreateServiceRequest,
) (client.Service, error) {
	if c.Failure != nil {
		return client.Service{}, c.Failure
	}

	c.CreatedServices = append(c.CreatedServices, body)

	return client.Service{Name: body.Name, Ports: body.Ports}, nil
}
