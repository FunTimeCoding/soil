package mock_client

import (
	"context"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"strings"
)

func (c *Client) SearchUsers(
	x context.Context,
	guild snowflake.ID,
	query string,
	limit int,
) ([]discord.Member, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	var result []discord.Member

	for _, m := range c.members[guild] {
		if strings.HasPrefix(m.User.Username, query) && len(result) < limit {
			result = append(result, m)
		}
	}

	return result, nil
}
