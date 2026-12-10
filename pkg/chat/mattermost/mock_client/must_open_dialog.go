package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustOpenDialog(
	x context.Context,
	v model.OpenDialogRequest,
) {
	errors.PanicOnError(c.OpenDialog(x, v))
}
