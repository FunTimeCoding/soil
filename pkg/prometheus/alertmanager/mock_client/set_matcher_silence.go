package mock_client

import (
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
	"github.com/prometheus/alertmanager/pkg/labels"
	"time"
)

func (c *Client) SetMatcherSilence(
	_ string,
	_ labels.Matchers,
	author string,
	_ string,
	_ time.Duration,
	_ *rule_list.List,
) (string, error) {
	if c.failure != nil {
		return "", c.failure
	}

	c.Authors = append(c.Authors, author)

	return "", nil
}
