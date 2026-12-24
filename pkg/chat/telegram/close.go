package telegram

import "github.com/funtimecoding/soil/pkg/relational"

func (c *Client) Close() {
	c.scope.Cancel()
	c.running.Wait()

	if c.mapper != nil {
		relational.CloseMapper(c.mapper)
	}
}
