package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) SearchChannels(
	x context.Context,
	t *model.Team,
	query string,
) ([]*model.Channel, error) {
	result, r, e := c.client.AutocompleteChannelsForTeamForSearch(
		x,
		t.Id,
		query,
	)

	if e != nil {
		return nil, wrapError(r, e)
	}

	return result, nil
}
