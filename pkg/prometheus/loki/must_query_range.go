package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/prometheus/types/message_meta"
	"time"
)

func (c *Client) MustQueryRange(
	x context.Context,
	query string,
	start time.Time,
	end time.Time,
	limit int,
) ([]*message.Message, *message_meta.Meta) {
	result, meta, e := c.QueryRange(x, query, start, end, limit)
	errors.PanicOnError(e)

	return result, meta
}
