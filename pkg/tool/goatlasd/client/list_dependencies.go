package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListDependencies(
	x context.Context,
	f *dependency_filter.Filter,
) ([]client.Dependency, error) {
	r, e := c.client.ListDependenciesWithResponse(
		x,
		&client.ListDependenciesParams{Host: f.Criteria().Host},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list dependencies", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
