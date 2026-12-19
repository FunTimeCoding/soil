package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
)

func (c *Client) ListWorkloads(
	_ context.Context,
	f *workload_filter.Filter,
) ([]client.Workload, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	s := f.Criteria()
	var result []client.Workload

	for _, v := range c.WorkloadList {
		if s.Host != nil && (v.HostName == nil || *v.HostName != *s.Host) {
			continue
		}

		if s.Source != nil && v.Source != *s.Source {
			continue
		}

		if s.Package != nil && (v.Package == nil || *v.Package != *s.Package) {
			continue
		}

		result = append(result, v)
	}

	return result, nil
}
