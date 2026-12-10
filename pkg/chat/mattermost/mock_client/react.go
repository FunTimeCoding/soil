package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) React(
	_ context.Context,
	_ *model.Post,
	_ string,
) error {
	return c.Failure
}
