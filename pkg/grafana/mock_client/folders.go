package mock_client

import (
	"context"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) Folders(context.Context) ([]*models.FolderSearchHit, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return []*models.FolderSearchHit{}, nil
}
