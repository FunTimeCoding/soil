package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) PostHasReaction(
	x context.Context,
	p *model.Post,
	reaction string,
) (bool, error) {
	if p.HasReactions {
		reactions, e := c.Reactions(x, p)

		if e != nil {
			return false, e
		}

		for _, r := range reactions {
			if r.EmojiName == reaction {
				return true, nil
			}
		}
	}

	return false, nil
}
