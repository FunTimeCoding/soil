package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/notation"
)

func (c *Client) SaveDashboard(
	_ context.Context,
	model any,
	folder string,
) error {
	if e := c.failures.Caller(); e != nil {
		return e
	}

	var result map[string]any
	notation.MustDecodeBytes(notation.Marshal(model), &result, false)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	identifier, _ := result[constant.IdentifierKey].(string)
	c.dashboards[identifier] = result
	c.editors[identifier] = constant.FixtureAccount
	c.placed[identifier] = folder

	return nil
}
