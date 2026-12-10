package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Reactions(
	_ context.Context,
	_ *model.Post,
) ([]*model.Reaction, error) {
	return nil, c.Failure
}
