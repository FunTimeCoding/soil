package mock_client

import "slices"

func (c *Client) Deleted() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.deleted)
}
