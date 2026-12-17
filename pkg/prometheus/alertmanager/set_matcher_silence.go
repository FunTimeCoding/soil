package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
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
	r *rule_list.List,
) (string, error) {
	if alert == "" {
		return "", validation.New("alert is required")
	}

	if r.Find(alert) == nil {
		return "", validation.New("rule not found: %s", alert)
	}

	for _, m := range narrow {
		if m.Name == constant.AlertnameLabel {
			return "", validation.New(
				"alertname comes from alert, not matchers",
			)
		}
	}

	if d == 0 {
		d = constant.AlertmanagerDefaultDuration
	}

	matchers := silenceMatchers(alert, narrow)
	s, e := c.matchingSilence(x, matchers)

	if e != nil {
		return "", e
	}

	t := time.Now()

	if s == nil {
		return c.postMatchers(x, "", matchers, author, comment, t, t.Add(d))
	}

	return c.postMatchers(
		x,
		s.Identifier,
		matchers,
		author,
		comment,
		*s.Start,
		t.Add(d),
	)
}
