package alert

import (
	"github.com/funtimecoding/soil/pkg/console"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/openapi"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/prometheus/alertmanager/api/v2/models"
	"maps"
	"slices"
)

func Import(
	v *models.GettableAlert,
	link *locator.Locator,
) *Alert {
	var remaining models.LabelSet

	if v.Labels != nil {
		remaining = make(models.LabelSet, len(v.Labels))
		maps.Copy(remaining, v.Labels)
	}

	state := *v.Status.State

	if state == "" {
		state = constant.None
	} else {
		if !slices.Contains(constant.AlertStates, state) {
			console.Format("Unexpected state: %s\n", state)
		}
	}

	var receivers []string

	for _, receiver := range v.Receivers {
		if receiver.Name == nil {
			continue
		}

		n := *receiver.Name

		switch n {
		case "":
			continue
		case "null":
			continue
		}

		receivers = append(receivers, n)
	}

	result := &Alert{
		MonitorIdentifier: monitorConstant.GoAlert.StringIdentifier(
			*v.Fingerprint,
		),
		Fingerprint: *v.Fingerprint,
		State:       state,
		Labels:      v.Labels,
		Receivers:   receivers,
		Remaining:   remaining,
		Raw:         v,
		Start:       openapi.ConvertTime(v.StartsAt),
		instance:    StripColon,
	}
	extractKey(&remaining, constant.AlertnameLabel, &result.Name)
	extractKey(&remaining, constant.SeverityLabel, &result.Severity)
	extractKey(&remaining, constant.SummaryLabel, &result.Summary)
	result.Summary = annotatedSummary(result.Summary, v.Annotations)
	extractKey(&remaining, constant.MessageLabel, &result.Message)
	extractKey(&remaining, constant.PrometheusLabel, &result.Prometheus)
	result.Link = result.buildLink(link)

	return result
}
