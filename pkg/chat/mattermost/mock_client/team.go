package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Team(
	_ context.Context,
	_ string,
) (*model.Team, error) {
	return nil, c.Failure
}
