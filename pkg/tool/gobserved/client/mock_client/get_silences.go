package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetSilences(
	_ context.Context,
	_ *client.GetSilencesParams,
) (*client.SilenceResult, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.Silences

	return &result, nil
}
