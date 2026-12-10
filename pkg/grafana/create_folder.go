package grafana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/refusal"
	"github.com/grafana/grafana-openapi-client-go/client/folders"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) CreateFolder(
	x context.Context,
	title string,
) (string, error) {
	r, e := c.client.Folders.CreateFolderWithParams(
		folders.NewCreateFolderParamsWithContext(x).WithBody(
			&models.CreateFolderCommand{Title: title},
		),
	)

	if e != nil {
		return "", refusal.Classify(e)
	}

	if r.Payload == nil {
		return "", unexpected.Format(
			"grafana created folder %s without answer",
			title,
		)
	}

	return r.Payload.UID, nil
}
