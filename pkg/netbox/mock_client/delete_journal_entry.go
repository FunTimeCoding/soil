package mock_client

import "context"

func (c *Client) DeleteJournalEntry(
	_ context.Context,
	_ int64,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return nil
}
