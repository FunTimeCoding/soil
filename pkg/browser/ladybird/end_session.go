package ladybird

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) endSession(
	x context.Context,
	session string,
) error {
	r, e := c.driverRequester().Send(
		x,
		request.New(
			http.MethodDelete,
			join.Slash([]string{constant.LadybirdSessionRoute, session}),
		).WithClose(),
	)

	if e != nil {
		return fmt.Errorf("end session: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
