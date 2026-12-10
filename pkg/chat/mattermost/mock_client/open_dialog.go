package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) OpenDialog(
	_ context.Context,
	_ model.OpenDialogRequest,
) error {
	return c.Failure
}
