package ladybird

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) classic(
	x context.Context,
	method string,
	route string,
	body any,
) error {
	c.mutex.Lock()
	session := c.session
	c.mutex.Unlock()

	if session == "" {
		return unavailable.Format(constant.LadybirdNotConnected)
	}

	r, e := c.driverRequester().Send(
		request.New(
			method,
			join.Slash([]string{constant.LadybirdSessionRoute, session, route}),
		).
			WithContext(x).
			WithNotation(body).
			WithRefusal(classicRefusal).
			WithClose(),
	)

	if e != nil {
		return fmt.Errorf("%s %s: %w", method, route, e)
	}

	errors.LogClose(r.Body)

	return nil
}
