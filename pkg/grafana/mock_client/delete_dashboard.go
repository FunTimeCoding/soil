package mock_client

import "context"

func (c *Client) DeleteDashboard(
	_ context.Context,
	identifier string,
) error {
	if e := c.failures.Caller(); e != nil {
		return e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.dashboards, identifier)
	c.deleted = append(c.deleted, identifier)

	return nil
}
