package alert_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"maps"
	"time"
)

func Alert(a *alert.Alert) server.Alert {
	var start string

	if a.Start != nil {
		start = a.Start.Format(time.RFC3339)
	}

	result := server.Alert{
		Name:        a.Name,
		State:       a.State,
		Severity:    a.Severity,
		Summary:     a.Summary,
		Fingerprint: a.Fingerprint,
		Start:       start,
		Receivers:   a.Receivers,
	}

	if len(a.Remaining) > 0 {
		labels := make(map[string]string, len(a.Remaining))
		maps.Copy(labels, a.Remaining)
		result.Labels = &labels
	}

	if a.Link != "" {
		result.Link = new(a.Link)
	}

	if a.Runbook != "" && a.Runbook != prometheusConstant.None {
		result.Runbook = new(a.Runbook)
	}

	return result
}
