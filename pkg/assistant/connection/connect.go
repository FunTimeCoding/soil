package connection

import (
	"context"
	"fmt"
	"github.com/coder/websocket"
	"github.com/funtimecoding/soil/pkg/assistant/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net"
	"net/http"
	"net/url"
)

func (c *Connection) connect(x context.Context) error {
	c.Lock()
	defer c.Unlock()
	host := c.host

	if _, _, f := net.SplitHostPort(host); f != nil {
		host = net.JoinHostPort(host, constant.Port)
	}

	u := &url.URL{Scheme: webConstant.Socket, Host: host, Path: constant.Path}
	s, r, e := websocket.Dial(x, u.String(), nil)

	if r != nil && r.Body != nil {
		defer errors.LogClose(r.Body)
	}

	if e != nil {
		if r != nil {
			text := fmt.Sprintf("%s: %s", constant.ConnectOperation, r.Status)

			if f := refusal.NewTable().Override(
				http.StatusForbidden,
				errorsConstant.ForbiddenClass,
			).Classify(r.StatusCode, text); f != nil {
				return f
			}

			return unexpected.Format("%s", text)
		}

		return e
	}

	s.SetReadLimit(constant.ReadLimit)
	c.connection = s
	c.subscribers = make(map[uint64]Subscriber)
	c.lastIdentifier = 0

	return c.authenticate(x)
}
