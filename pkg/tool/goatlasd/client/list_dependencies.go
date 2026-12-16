package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListDependencies(
	x context.Context,
	place string,
) ([]client.Dependency, error) {
	p := &client.ListDependenciesParams{}

	if place != "" {
		p.Place = &place
	}

	r, e := c.client.ListDependenciesWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list dependencies", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
