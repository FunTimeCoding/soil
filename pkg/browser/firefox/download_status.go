package firefox

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/firefox/download"
)

func (c *Client) DownloadStatus(x context.Context, identifier int) ([]*download.Download, error) {
	parameters := map[string]any{}

	if identifier > 0 {
		parameters["download_id"] = identifier
	}

	r, e := c.send(x, "download_status", parameters)

	if e != nil {
		return nil, fmt.Errorf("download status: %w", e)
	}

	var result []*download.Download

	if f := json.Unmarshal(r.Result, &result); f != nil {
		return nil, fmt.Errorf("download status: %w", f)
	}

	return result, nil
}
