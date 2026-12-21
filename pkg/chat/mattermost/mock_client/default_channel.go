package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) DefaultChannel(context.Context) (*model.Channel, error) {
	return nil, not_configured.Format("no default channel configured")
}
