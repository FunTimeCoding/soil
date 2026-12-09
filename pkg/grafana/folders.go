package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/folders"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) Folders(x context.Context) ([]*models.FolderSearchHit, error) {
	r, e := c.client.Folders.GetFolders(
		folders.NewGetFoldersParamsWithContext(x),
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return r.Payload, nil
}
