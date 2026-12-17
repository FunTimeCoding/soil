package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
	"time"
)

func (c *Client) SetSilence(
	x context.Context,
	alert string,
	comment string,
	d time.Duration,
	r *rule_list.List,
) (string, error) {
	return c.SetMatcherSilence(x, alert, nil, c.author, comment, d, r)
}
