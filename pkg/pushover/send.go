package pushover

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/pushover/constant"
	"github.com/funtimecoding/soil/pkg/pushover/notification"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) Send(s string) error {
	r, e := c.requester.Send(
		context.Background(),
		request.New(http.MethodPost, constant.Message).WithNotation(
			notification.New(c.user, c.token, s),
		),
	)

	if e != nil {
		return e
	}

	errors.LogClose(r.Body)

	return nil
}
