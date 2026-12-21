package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) DefaultChannel(x context.Context) (*model.Channel, error) {
	if c.channelName == "" {
		return nil, not_configured.Format("no default channel configured")
	}

	t, e := c.DefaultTeam(x)

	if e != nil {
		return nil, e
	}

	c.defaults.Lock()
	defer c.defaults.Unlock()

	if c.channel != nil {
		return c.channel, nil
	}

	result, f := c.Channel(x, channel_query.New().Team(t).Name(c.channelName))

	if f != nil {
		return nil, f
	}

	c.channel = result

	return result, nil
}
