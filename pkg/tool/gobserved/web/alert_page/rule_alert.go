package alert_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func ruleAlert(
	r *rule.Rule,
	a *alert.Alert,
) *v1.Alert {
	if r == nil || r.RawAlert == nil || a.Raw == nil {
		return nil
	}

	for _, v := range r.RawAlert.Alerts {
		if len(v.Labels) != len(a.Raw.Labels) {
			continue
		}

		same := true

		for k, w := range v.Labels {
			if a.Raw.Labels[string(k)] != string(w) {
				same = false

				break
			}
		}

		if same {
			return v
		}
	}

	return nil
}
