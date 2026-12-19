package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) PostSimple(
	x context.Context,
	channel *model.Channel,
	message string,
) (*model.Post, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := &model.Post{ChannelId: channel.Id, Message: message}
	c.Posted = append(c.Posted, result)

	return result, nil
}
