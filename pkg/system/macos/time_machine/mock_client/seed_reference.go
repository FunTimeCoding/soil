package mock_client

import "time"

func (c *Client) SeedReference(reference time.Time) {
	c.references = append(c.references, reference)
}
