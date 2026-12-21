package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/element"
)

func (c *Client) Click(
	x context.Context,
	identifier int,
	selector string,
) (*element.Element, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return element.Stub(), e
	}

	if _, _, f := c.findTab(identifier); f != nil {
		return element.Stub(), f
	}

	result := element.New()
	result.Selector = selector
	result.Tag = "button"

	return result, nil
}
