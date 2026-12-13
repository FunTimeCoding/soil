package mock_client

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"

func (c *Client) Silences(_ bool) ([]*silence.Silence, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return c.Seeded, nil
}
