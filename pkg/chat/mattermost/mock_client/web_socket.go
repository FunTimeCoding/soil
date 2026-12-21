package mock_client

import "github.com/mattermost/mattermost/server/public/model"

func (c *Client) WebSocket() *model.WebSocketClient {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.socket == nil {
		return nil
	}

	return c.socket.WebSocket()
}
