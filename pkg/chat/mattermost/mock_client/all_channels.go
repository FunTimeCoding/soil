package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) AllChannels(
	_ context.Context,
	_ int,
	_ int,
) ([]*model.ChannelWithTeamData, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.ChannelList, nil
}
