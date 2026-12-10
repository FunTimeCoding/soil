package counting_mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Me(x context.Context) (*model.User, error) {
	c.me.Add(1)

	return c.Client.Me(x)
}
