package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) ListServices(
	_ context.Context,
	device string,
	machine string,
) ([]*client.Service, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.ListedServices = append(c.ListedServices, join.Space(device, machine))

	return c.ServiceList, nil
}
