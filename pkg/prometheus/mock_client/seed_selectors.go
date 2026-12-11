package mock_client

import "github.com/funtimecoding/soil/pkg/prometheus/types/selector"

func (c *Client) SeedSelectors(
	query string,
	v ...*selector.Selector,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.selected[query] = v
}
