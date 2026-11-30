package mock_client

import "github.com/disgoorg/snowflake/v2"

func (c *Client) Clear(channel snowflake.ID) (int, error) {
	if c.Failure != nil {
		return 0, c.Failure
	}

	var deleted int

	for len(c.messages[channel]) > 0 {
		if e := c.DeleteMessage(channel, c.messages[channel][0].ID); e != nil {
			return deleted, e
		}

		deleted++
	}

	return deleted, nil
}
