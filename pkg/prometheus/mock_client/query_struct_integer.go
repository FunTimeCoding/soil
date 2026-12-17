package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/result/generic/integer"
	"time"
)

func (c *Client) QueryStructInteger(
	x context.Context,
	_ string,
	_ int,
	_ time.Time,
) (*integer.Result, error) {
	return nil, c.Failure
}
