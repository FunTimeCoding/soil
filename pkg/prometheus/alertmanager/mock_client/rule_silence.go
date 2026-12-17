package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
)

func (c *Client) RuleSilence(x context.Context, _ string) (*silence.Silence, error) {
	return nil, c.failure
}
