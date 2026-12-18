package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/prometheus/types/message_meta"
	"time"
)

func (c *Client) QueryRange(
	x context.Context,
	query string,
	_ time.Time,
	_ time.Time,
	limit int,
) ([]*message.Message, *message_meta.Meta, error) {
	if e := x.Err(); e != nil {
		return nil, nil, e
	}

	c.Asked = append(c.Asked, query)
	c.Limits = append(c.Limits, limit)

	if c.Failure != nil {
		return nil, nil, c.Failure
	}

	if answer, okay := c.answers[query]; okay {
		return answer, nil, nil
	}

	return c.Messages, nil, nil
}
