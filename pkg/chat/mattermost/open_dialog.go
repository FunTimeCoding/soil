package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) OpenDialog(
	x context.Context,
	v model.OpenDialogRequest,
) error {
	r, e := c.client.OpenInteractiveDialog(x, v)

	return wrapError(r, e)
}
