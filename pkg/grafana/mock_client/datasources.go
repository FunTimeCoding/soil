package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"slices"
)

func (c *Client) Datasources(context.Context) ([]*datasource.Datasource, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.datasources), nil
}
