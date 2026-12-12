package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListServices(
	x context.Context,
	device string,
	machine string,
) ([]*client.Service, error) {
	p := &client.ListServicesParams{}

	if device != "" {
		p.Device = &device
	}

	if machine != "" {
		p.VirtualMachine = &machine
	}

	r, e := c.client.ListServicesWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list services", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
