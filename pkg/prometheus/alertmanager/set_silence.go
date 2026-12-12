package alertmanager

import (
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
	"time"
)

func (c *Client) SetSilence(
	alert string,
	comment string,
	d time.Duration,
	r *rule_list.List,
) (string, error) {
	return c.SetMatcherSilence(alert, nil, c.author, comment, d, r)
}
