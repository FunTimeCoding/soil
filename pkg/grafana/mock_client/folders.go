package mock_client

import (
	"context"
	"github.com/grafana/grafana-openapi-client-go/models"
	"slices"
)

func (c *Client) Folders(context.Context) ([]*models.FolderSearchHit, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.folders), nil
}
