package assistant_server

import (
	"github.com/coder/websocket"
	"github.com/funtimecoding/soil/pkg/errors"
	"net"
)

func closeNow(c *websocket.Conn) {
	if e := c.CloseNow(); !errors.Is(e, net.ErrClosed) {
		errors.Log(e)
	}
}
