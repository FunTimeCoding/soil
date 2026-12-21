package ladybird

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket/wsjson"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"net"
	"time"
)

func (c *Client) exchange(
	x context.Context,
	method string,
	parameters any,
	refuse func(string, string) error,
) (json.RawMessage, error) {
	if e := x.Err(); e != nil {
		return nil, fmt.Errorf("%s: %w", method, e)
	}

	lifetime, running := c.scope.Context()

	if !running {
		return nil, unavailable.Format(constant.LadybirdNotConnected)
	}

	c.mutex.Lock()
	connection := c.connection
	lost := c.lost
	c.mutex.Unlock()

	if connection == nil {
		return nil, unavailable.Format(constant.LadybirdNotConnected)
	}

	identifier := int(c.identifier.Add(1))
	channel := make(chan *message.Reply, 1)
	c.mutex.Lock()
	c.pending[identifier] = channel
	c.mutex.Unlock()

	defer c.forget(identifier)
	w, cancel := context.WithTimeout(
		context.WithoutCancel(x),
		constant.LadybirdSendTimeout,
	)
	defer cancel()
	e := wsjson.Write(
		w,
		connection,
		message.NewRequest(identifier, method, parameters),
	)

	if e != nil {
		if errors.Is(e, net.ErrClosed) {
			return nil, unavailable.Format(
				"%s: %s",
				method,
				constant.LadybirdNotConnected,
			)
		}

		return nil, fmt.Errorf("%s: %w", method, e)
	}

	select {
	case r := <-channel:
		return reply(method, r, refuse)
	case <-x.Done():
		return nil, fmt.Errorf("%s: %w", method, x.Err())
	case <-lifetime.Done():
		return nil, unavailable.Format(constant.LadybirdNotConnected)
	case <-lost:
		return nil, unavailable.Format(constant.LadybirdNotConnected)
	case <-time.After(constant.LadybirdSendTimeout):
		return nil, timeout.Format("%s: no reply", method)
	}
}
