package alert_tester

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"time"
)

func PendingRule(
	name string,
	severity string,
	holds time.Duration,
	state v1.AlertState,
	since time.Time,
	instance string,
) *rule.Rule {
	return rule.NewAlert(
		&v1.AlertingRule{
			Name:     name,
			Duration: holds.Seconds(),
			Labels: model.LabelSet{
				prometheusConstant.SeverityKey: model.LabelValue(severity),
			},
			Alerts: []*v1.Alert{
				{
					ActiveAt: since,
					State:    state,
					Labels: model.LabelSet{
						"alertname": model.LabelValue(name),
						"instance":  model.LabelValue(instance),
					},
				},
			},
		},
		&v1.RuleGroup{Name: "general"},
	)
}
