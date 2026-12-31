package mock_client

import "time"

func (c *Client) SeedSnapshot(snapshot time.Time) {
	c.snapshots = append(c.snapshots, snapshot)
}
