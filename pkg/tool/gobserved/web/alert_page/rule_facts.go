package alert_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/web/component/fact"
	"time"
)

func ruleFacts(
	f *fact.Fact,
	a *alert.Alert,
	r *rule.Rule,
) *fact.Fact {
	f.Section("Rule")

	if r == nil {
		return f.Row("Rule", constant.RuleUnread)
	}

	f.Row("Group", r.Group).
		Row("Query", r.Query).
		Row("For", (time.Duration(r.Duration)*time.Second).String()).
		Row("Health", string(r.Health))

	if !r.RawAlert.LastEvaluation.IsZero() {
		f.Row("Evaluated", soilTime.FormatCompact(r.RawAlert.LastEvaluation))
	}

	if v := ruleAlert(r, a); v != nil {
		f.Row("Value", v.Value)
	}

	return f
}
