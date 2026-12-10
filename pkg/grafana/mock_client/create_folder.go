package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/grafana/grafana-openapi-client-go/models"
)

func (c *Client) CreateFolder(
	_ context.Context,
	title string,
) (string, error) {
	if e := c.failures.Caller(); e != nil {
		return "", e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	result := join.Dash([]string{"folder", title})
	c.folders = append(
		c.folders,
		&models.FolderSearchHit{UID: result, Title: title},
	)

	return result, nil
}
