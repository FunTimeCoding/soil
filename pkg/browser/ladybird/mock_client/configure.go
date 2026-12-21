package mock_client

import "github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"

func (c *Client) Configure(o *ladybird_option.Option) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.event = o.Event
	c.setup = o
}
