package mock_client

import "github.com/funtimecoding/soil/pkg/browser/constant"

func (c *Client) AddTab(
	identifier string,
	title string,
	locator string,
) {
	c.add(identifier, title, locator, constant.ChromiumPageTabType)
}
