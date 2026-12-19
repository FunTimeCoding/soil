package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) ListWorkloads(
	x context.Context,
	f *workload_filter.Filter,
) ([]client.Workload, error) {
	s := f.Criteria()
	r, e := c.client.ListWorkloadsWithResponse(
		x,
		&client.ListWorkloadsParams{
			Host:    s.Host,
			Source:  s.Source,
			Package: s.Package,
		},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("list workloads", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
