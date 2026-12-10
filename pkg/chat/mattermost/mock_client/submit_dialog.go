package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) SubmitDialog(
	_ context.Context,
	_ model.SubmitDialogRequest,
) (*model.SubmitDialogResponse, error) {
	return nil, c.Failure
}
