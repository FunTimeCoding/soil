package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustSubmitDialog(
	x context.Context,
	v model.SubmitDialogRequest,
) *model.SubmitDialogResponse {
	result, e := c.SubmitDialog(x, v)
	errors.PanicOnError(e)

	return result
}
