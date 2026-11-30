package ladybird

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"io"
	"net/http"
	"strings"
)

func (c *Client) classic(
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

	q, e := http.NewRequest(
		method,
		c.driverLocator(
			join.Slash([]string{constant.LadybirdSessionRoute, session, route}),
		),
		strings.NewReader(notation.Encode(body, false)),
	)
	errors.PanicOnError(e)
	q.Close = true
	r, f := c.pool.Client().Do(q)

	if f != nil {
		return fmt.Errorf("%s %s: %w", method, route, f)
	}

	defer errors.LogClose(r.Body)
	b, g := io.ReadAll(r.Body)

	if g != nil {
		return fmt.Errorf("%s %s: %w", method, route, g)
	}

	if r.StatusCode == http.StatusOK {
		return nil
	}

	v := response.NewClassic()

	if notation.DecodeBytes(b, v) != nil || v.Value.Error == "" {
		return fmt.Errorf("%s %s: status %d", method, route, r.StatusCode)
	}

	return fmt.Errorf(
		"%s %s: %w",
		method,
		route,
		refusal(v.Value.Error, v.Value.Message),
	)
}
