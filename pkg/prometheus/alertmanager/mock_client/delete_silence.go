package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"slices"
)

func (c *Client) DeleteSilence(x context.Context, identifier string) error {
	if c.failure != nil {
		return c.failure
	}

	c.Deleted = append(c.Deleted, identifier)
	c.Seeded = slices.DeleteFunc(
		c.Seeded,
		func(s *silence.Silence) bool { return s.Identifier == identifier },
	)

	return nil
}
