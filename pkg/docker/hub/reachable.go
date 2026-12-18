package hub

import (
	"context"
	"github.com/funtimecoding/soil/pkg/docker/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Reachable(x context.Context) error {
	var result map[string]any

	return c.requester.Notation(x, request.Get(constant.ProbeImage), &result)
}
