package mock_client

import "github.com/funtimecoding/soil/pkg/prometheus/types/selector"

func (c *Client) SeedSelected(
	query string,
	metrics ...string,
) {
	var result []*selector.Selector

	for _, m := range metrics {
		result = append(result, selector.New(m))
	}

	c.SeedSelectors(query, result...)
}
