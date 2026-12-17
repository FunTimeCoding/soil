package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/advanced_option"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/statistic"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (c *Client) MustAlerts(
	x context.Context,
	p *advanced_option.Alert,
	f *alert_filter.Filter,
	r *rule_list.List,
) ([]*alert.Alert, *statistic.Statistic) {
	v, s, e := c.Alerts(x, p, f, r)
	errors.PanicOnError(e)

	return v, s
}
