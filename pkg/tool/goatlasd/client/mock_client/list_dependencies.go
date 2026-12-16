package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
)

func (c *Client) ListDependencies(
	_ context.Context,
	place string,
) ([]client.Dependency, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := []client.Dependency{}

	for _, d := range c.DependencyList {
		if place == "" || d.PlaceName != nil && *d.PlaceName == place {
			result = append(result, d)
		}
	}

	return result, nil
}
