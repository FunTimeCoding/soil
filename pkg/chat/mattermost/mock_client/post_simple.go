package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) PostSimple(
	_ context.Context,
	channel *model.Channel,
	message string,
) (*model.Post, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	result := &model.Post{ChannelId: channel.Id, Message: message}
	c.Posted = append(c.Posted, result)

	return result, nil
}
