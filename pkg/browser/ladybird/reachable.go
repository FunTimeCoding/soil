package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Reachable(x context.Context) error {
	r, e := c.driverRequester().Send(
		request.Get(constant.LadybirdStatusRoute).WithContext(x).WithClose(),
	)

	if e != nil {
		return e
	}

	errors.LogClose(r.Body)

	return nil
}
