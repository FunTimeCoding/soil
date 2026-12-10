package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) FileInformation(
	x context.Context,
	identifier string,
) (*model.FileInfo, error) {
	result, r, e := c.client.GetFileInfo(x, identifier)

	return result, wrapError(r, e)
}
