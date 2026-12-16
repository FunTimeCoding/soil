package firefox

import (
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (c *Client) AwaitLoad(
	identifier int,
	selector string,
	timeout int,
) (*tab.Tab, error) {
	parameters := map[string]any{"tab_id": identifier}

	if selector != "" {
		parameters["selector"] = selector
	}

	if timeout > 0 {
		parameters["timeout"] = timeout
	}

	r, e := c.send("await_load", parameters)

	if e != nil {
		return tab.Stub(), fmt.Errorf("await load: %w", e)
	}

	var result *tab.Tab

	if f := json.Unmarshal(r.Result, &result); f != nil {
		return tab.Stub(), fmt.Errorf("await load: %w", f)
	}

	return result, nil
}
