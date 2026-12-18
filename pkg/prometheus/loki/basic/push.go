package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/stream"
	"github.com/funtimecoding/soil/pkg/prometheus/types/stream_payload"
)

func (c *Client) Push(x context.Context, s ...*stream.Stream) error {
	return c.Post(
		x,
		constant.LokiPush,
		notation.Marshal(stream_payload.New(s...)),
	)
}
