package mock_client

import (
	"context"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) Search(context.Context) (models.HitList, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return models.HitList{}, nil
}
