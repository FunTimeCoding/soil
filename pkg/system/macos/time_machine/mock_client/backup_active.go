package mock_client

import "context"

func (c *Client) BackupActive(context.Context) (bool, error) {
	if e := c.failures.Caller(); e != nil {
		return false, e
	}

	return c.active, nil
}
