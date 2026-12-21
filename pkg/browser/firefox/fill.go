package firefox

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/firefox/element"
)

func (c *Client) Fill(
	x context.Context,
	identifier int,
	selector string,
	value string,
	direct bool,
) (*element.Element, error) {
	r, e := c.send(
		x,
		"fill",
		map[string]any{
			"tab_id":   identifier,
			"selector": selector,
			"value":    value,
			"direct":   direct,
		},
	)

	if e != nil {
		return element.Stub(), fmt.Errorf("fill: %w", e)
	}

	var result *element.Element

	if f := json.Unmarshal(r.Result, &result); f != nil {
		return element.Stub(), fmt.Errorf("fill: %w", f)
	}

	return result, nil
}
