package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) UploadFile(
	_ context.Context,
	_ *model.Channel,
	_ string,
	_ []byte,
) (*model.FileInfo, error) {
	return nil, c.Failure
}
