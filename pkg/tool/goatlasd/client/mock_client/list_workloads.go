package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
)

func (c *Client) ListWorkloads(
	_ context.Context,
	place string,
	source string,
	packageName string,
) ([]client.Workload, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	var result []client.Workload

	for _, v := range c.WorkloadList {
		if place != "" && (v.HostName == nil || *v.HostName != place) {
			continue
		}

		if source != "" && v.Source != source {
			continue
		}

		if packageName != "" && (v.Package == nil || *v.Package != packageName) {
			continue
		}

		result = append(result, v)
	}

	return result, nil
}
