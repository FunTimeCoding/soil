package mock_client

import "github.com/funtimecoding/soil/pkg/browser/chromium/tab"

func (c *Client) add(
	identifier string,
	title string,
	locator string,
	kind string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	t := tab.Tab{
		Identifier: identifier,
		Title:      title,
		Type:       kind,
		Locator:    locator,
	}
	c.tabs = append(c.tabs, &t)
}
