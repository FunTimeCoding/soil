package telemetry

import (
	"context"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
)

func (c *Client) Record(
	x context.Context,
	r *record.Record,
) {
	y := context.WithoutCancel(x)
	c.group.Go(
		func() {
			c.send(y, r)
		},
	)
}
