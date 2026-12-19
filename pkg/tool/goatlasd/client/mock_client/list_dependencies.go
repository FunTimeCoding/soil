package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
)

func (c *Client) ListDependencies(
	_ context.Context,
	f *dependency_filter.Filter,
) ([]client.Dependency, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	host := f.Criteria().Host
	result := []client.Dependency{}

	for _, d := range c.DependencyList {
		if host == nil || d.HostName != nil && *d.HostName == *host {
			result = append(result, d)
		}
	}

	return result, nil
}
