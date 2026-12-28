package pushover

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/pushover/constant"
	"github.com/funtimecoding/soil/pkg/pushover/notification"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) Send(
	x context.Context,
	s string,
) error {
	n := notification.New(c.user, c.token, s)
	n.SetPriority(c.priority)
	r, e := c.requester.Send(
		x,
		request.New(http.MethodPost, constant.Message).WithNotation(n),
	)

	if e != nil {
		return e
	}

	errors.LogClose(r.Body)

	return nil
}
