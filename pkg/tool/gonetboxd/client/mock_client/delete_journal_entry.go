package mock_client

import "context"

func (c *Client) DeleteJournalEntry(
	_ context.Context,
	_ int64,
) error {
	return c.Failure
}
