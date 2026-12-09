package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) Consent(context.Context) (*response.Consent, error) {
	return response.NewConsent(), nil
}
