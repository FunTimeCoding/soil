package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/stream"
	"time"
)

func (c *Client) Push(
	x context.Context,
	labels map[string]string,
	lines ...string,
) error {
	s := stream.New(labels)

	for _, l := range lines {
		s.Add(time.Now(), l)
	}

	return c.basic.Push(x, s)
}
