package assistant_server

import (
	"context"
	"github.com/coder/websocket"
)

func say(
	x context.Context,
	c *websocket.Conn,
	notation string,
) error {
	return c.Write(x, websocket.MessageText, []byte(notation))
}
