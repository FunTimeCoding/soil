package mock_client

import "github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"

func (c *Client) Preloads() []*request.Preload {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return append([]*request.Preload{}, c.preloads...)
}
