package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
)

func (c *Client) MustSilences(x context.Context, expired bool) []*silence.Silence {
	result, e := c.Silences(x, expired)
	errors.PanicOnError(e)

	return result
}
