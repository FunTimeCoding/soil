package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func ChartRule(
	name string,
	query string,
) *rule.Rule {
	return rule.NewAlert(
		&v1.AlertingRule{Name: name, Query: query, Health: "ok"},
		&v1.RuleGroup{Name: "golf"},
	)
}
