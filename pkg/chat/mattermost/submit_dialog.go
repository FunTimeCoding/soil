package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) SubmitDialog(
	x context.Context,
	v model.SubmitDialogRequest,
) (*model.SubmitDialogResponse, error) {
	result, r, e := c.client.SubmitInteractiveDialog(x, v)

	return result, wrapError(r, e)
}
