package firefox

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (c *Client) Tabs(x context.Context) ([]*tab.Tab, error) {
	r, e := c.send(x, "list_tabs", nil)

	if e != nil {
		return nil, fmt.Errorf("list tabs: %w", e)
	}

	var result []*tab.Tab

	if f := json.Unmarshal(r.Result, &result); f != nil {
		return nil, fmt.Errorf("list tabs: %w", f)
	}

	return result, nil
}
