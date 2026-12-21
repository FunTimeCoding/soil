package ladybird

import "github.com/coder/websocket"

func (c *Client) lose(
	connection *websocket.Conn,
	lost chan struct{},
) {
	c.mutex.Lock()

	if c.connection == connection {
		c.connection = nil
	}

	c.mutex.Unlock()
	close(lost)
}
