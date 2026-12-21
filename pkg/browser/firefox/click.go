package firefox

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/firefox/element"
)

func (c *Client) Click(
	x context.Context,
	identifier int,
	selector string,
) (*element.Element, error) {
	r, e := c.send(
		x,
		"click",
		map[string]any{"tab_id": identifier, "selector": selector},
	)

	if e != nil {
		return element.Stub(), fmt.Errorf("click: %w", e)
	}

	var result *element.Element

	if f := json.Unmarshal(r.Result, &result); f != nil {
		return element.Stub(), fmt.Errorf("click: %w", f)
	}

	return result, nil
}
