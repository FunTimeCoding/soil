package mock_client

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
)

func (c *Client) CustomerInformation(context.Context) (*models.InfoScheme, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return &models.InfoScheme{}, nil
}
