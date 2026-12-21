package connection

import (
	"github.com/coder/websocket"
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"net"
)

func (c *Connection) Close() {
	c.Lock()
	s := c.connection
	c.connection = nil
	c.Unlock()

	if s == nil {
		return
	}

	e := s.Close(websocket.StatusNormalClosure, "")

	if !errors.Is(e, io.EOF) && !errors.Is(e, net.ErrClosed) {
		errors.Log(e)
	}
}
