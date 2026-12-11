package mock_client

import (
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
	"github.com/prometheus/alertmanager/pkg/labels"
	"time"
)

func (c *Client) SetMatcherSilence(
	_ string,
	_ labels.Matchers,
	_ string,
	_ time.Duration,
	_ *rule_list.List,
) (string, error) {
	return "", c.failure
}
