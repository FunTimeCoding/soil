package mock_client

import "github.com/funtimecoding/soil/pkg/grafana/constant"

func (c *Client) SavedTitle(identifier string) string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	result, _ := c.dashboards[identifier][constant.TitleKey].(string)

	return result
}
