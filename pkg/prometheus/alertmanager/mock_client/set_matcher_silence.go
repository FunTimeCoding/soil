package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
	"github.com/prometheus/alertmanager/api/v2/models"
	"github.com/prometheus/alertmanager/pkg/labels"
	"time"
)

func (c *Client) SetMatcherSilence(
	x context.Context,
	alert string,
	narrow labels.Matchers,
	author string,
	comment string,
	d time.Duration,
	_ *rule_list.List,
) (string, error) {
	if c.failure != nil {
		return "", c.failure
	}

	c.Authors = append(c.Authors, author)
	c.Silenced = append(c.Silenced, alert)
	c.Narrowed = append(c.Narrowed, narrow)
	c.Comments = append(c.Comments, comment)
	c.Durations = append(c.Durations, d)
	matchers := []*models.Matcher{equal(constant.AlertnameLabel, alert)}

	for _, m := range narrow {
		matchers = append(matchers, equal(m.Name, m.Value))
	}

	start := time.Now()
	end := start.Add(d)
	s := silence.NewFromMatchers(&start, &end, matchers)
	s.Identifier = alert
	s.Rule = alert
	s.Author = author
	s.Comment = comment
	s.State = constant.ActiveState
	c.Seeded = append(c.Seeded, s)

	return alert, nil
}
