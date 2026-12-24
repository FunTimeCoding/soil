package pending

import (
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"time"
)

func New(
	r *rule.Rule,
	a *v1.Alert,
) *Pending {
	labels := make(map[string]string, len(a.Labels))

	for k, v := range a.Labels {
		labels[string(k)] = string(v)
	}

	return &Pending{
		Rule:      r.Name,
		Severity:  r.Severity,
		Labels:    labels,
		StartTime: a.ActiveAt,
		Fires:     a.ActiveAt.Add(time.Duration(r.Duration) * time.Second),
	}
}
