package assistant_server

import (
	"context"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/funtimecoding/soil/pkg/assistant/connection/subscribe_command"
	"github.com/funtimecoding/soil/pkg/assistant/message"
	"github.com/funtimecoding/soil/pkg/assistant/types/authenticate_command"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Server) converse(
	x context.Context,
	c *websocket.Conn,
	invalid bool,
) {
	defer closeNow(c)
	c.SetReadLimit(-1)

	if say(x, c, `{"type":"auth_required"}`) != nil {
		return
	}

	var a authenticate_command.Command

	if wsjson.Read(x, c, &a) != nil {
		return
	}

	if invalid {
		errors.Log(say(x, c, `{"type":"auth_invalid"}`))

		return
	}

	if say(x, c, `{"type":"auth_ok"}`) != nil {
		return
	}

	var b subscribe_command.SubscribeCommand

	if wsjson.Read(x, c, &b) != nil {
		return
	}

	s.mutex.Lock()
	s.socket = c
	s.identifier = b.Identifier
	s.subscription++
	s.mutex.Unlock()
	signal(s.subscribed)

	for {
		var m message.Message

		if wsjson.Read(x, c, &m) != nil {
			return
		}
	}
}
