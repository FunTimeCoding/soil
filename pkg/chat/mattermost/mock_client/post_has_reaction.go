package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) PostHasReaction(
	_ context.Context,
	_ *model.Post,
	_ string,
) (bool, error) {
	return false, c.Failure
}
