package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/download"
)

func (c *Client) DownloadFile(
	x context.Context,
	l string,
	path string,
) (*download.Download, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return download.Stub(), e
	}

	c.downloadIdentifier++
	result := download.New()
	result.Identifier = c.downloadIdentifier
	result.Locator = l
	result.Path = path
	result.State = "in_progress"
	c.downloads = append(c.downloads, result)

	return result, nil
}
