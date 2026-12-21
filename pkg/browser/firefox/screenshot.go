package firefox

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/firefox/capture"
)

func (c *Client) Screenshot(x context.Context, identifier int) (*capture.Capture, error) {
	r, e := c.send(x, "screenshot", map[string]any{"tab_id": identifier})

	if e != nil {
		return capture.Stub(), fmt.Errorf("screenshot: %w", e)
	}

	var result *capture.Capture

	if f := json.Unmarshal(r.Result, &result); f != nil {
		return capture.Stub(), fmt.Errorf("screenshot: %w", f)
	}

	return result, nil
}
