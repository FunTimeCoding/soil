package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetLogFiles(x context.Context) ([]client.LogFile, error) {
	r, e := c.client.GetLogFilesWithResponse(x)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("log files", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
