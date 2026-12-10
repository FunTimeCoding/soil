package mock_client

import "github.com/prometheus/client_golang/api/prometheus/v1"

func (c *Client) Metadata(metric string) (map[string][]v1.Metadata, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	result := make(map[string][]v1.Metadata)

	for name, m := range c.metadata {
		if metric == "" || metric == name {
			result[name] = m
		}
	}

	return result, nil
}
