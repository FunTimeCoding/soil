package mock_client

import "github.com/funtimecoding/soil/pkg/strings/join"

func (c *Client) record(v ...string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.calls = append(c.calls, join.Space(v...))
}
