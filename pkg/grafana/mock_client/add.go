package mock_client

import "github.com/funtimecoding/soil/pkg/grafana/constant"

func (c *Client) Add(
	identifier string,
	title string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.dashboards[identifier] = map[string]any{
		constant.IdentifierKey: identifier,
		constant.TitleKey:      title,
	}
	c.editors[identifier] = constant.FixtureEditor
}
