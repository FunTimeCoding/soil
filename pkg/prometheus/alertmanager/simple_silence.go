package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (c *Client) SimpleSilence(
	x context.Context,
	alert string,
	r *rule_list.List,
) (string, error) {
	return c.SetSilence(x, alert, "", 0, r)
}
