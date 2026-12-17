package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (c *Client) MustSimpleSilence(
	x context.Context,
	alert string,
	r *rule_list.List,
) string {
	result, e := c.SimpleSilence(x, alert, r)
	errors.PanicOnError(e)

	return result
}
