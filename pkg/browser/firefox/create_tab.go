package firefox

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (c *Client) CreateTab(x context.Context, l string) (*tab.Tab, error) {
	r, e := c.send(x, "create_tab", map[string]string{"url": l})

	if e != nil {
		return tab.Stub(), fmt.Errorf("create tab: %w", e)
	}

	var result *tab.Tab

	if f := json.Unmarshal(r.Result, &result); f != nil {
		return tab.Stub(), fmt.Errorf("create tab: %w", f)
	}

	return result, nil
}
