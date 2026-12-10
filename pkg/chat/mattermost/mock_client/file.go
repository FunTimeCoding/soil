package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) File(
	_ context.Context,
	identifier string,
) ([]byte, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, not_found.New(constant.MattermostFileField, identifier)
}
