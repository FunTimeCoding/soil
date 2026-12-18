package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Reachable(x context.Context) error {
	r, e := c.driverRequester().Send(
		x,
		request.Get(constant.LadybirdStatusRoute).WithClose(),
	)

	if e != nil {
		return e
	}

	errors.LogClose(r.Body)

	return nil
}
