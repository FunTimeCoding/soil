package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
)

func (c *Client) Silences(x context.Context, _ bool) ([]*silence.Silence, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return c.Seeded, nil
}
