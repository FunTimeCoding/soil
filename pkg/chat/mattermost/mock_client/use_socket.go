package mock_client

import "github.com/funtimecoding/soil/pkg/chat/face"

func (c *Client) UseSocket(s face.MattermostSocketSource) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.socket = s
}
