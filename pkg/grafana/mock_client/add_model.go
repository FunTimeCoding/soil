package mock_client

import (
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) AddModel(model string) {
	var result map[string]any
	notation.MustDecodeBytes([]byte(model), &result, false)
	identifier, _ := result[constant.IdentifierKey].(string)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.dashboards[identifier] = result
	c.editors[identifier] = constant.FixtureEditor
}
