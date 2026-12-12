package basic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Reachable(x context.Context) error {
	var v map[string]any

	return c.requester.Notation(
		request.Absolute(
			c.base.Copy().Path(constant.LokiBuildInformation).String(),
		).WithContext(x),
		&v,
	)
}
