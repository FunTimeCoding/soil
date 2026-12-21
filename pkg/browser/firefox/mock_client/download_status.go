package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/download"
)

func (c *Client) DownloadStatus(x context.Context, identifier int) ([]*download.Download, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	if identifier <= 0 {
		return c.downloads, nil
	}

	var result []*download.Download

	for _, d := range c.downloads {
		if d.Identifier == identifier {
			result = append(result, d)
		}
	}

	return result, nil
}
