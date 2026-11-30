package mock_client

import "github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"

func (c *Client) AddPreloadScript(
	declaration string,
	channel string,
) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.preloads = append(c.preloads, request.NewPreload(declaration, channel))

	return nil
}
