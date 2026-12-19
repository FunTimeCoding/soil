package metric_convert

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"time"
)

func Rule(r *rule.Rule) server.Rule {
	result := server.Rule{
		Name:   r.Name,
		Group:  r.Group,
		Health: string(r.Health),
		Query:  r.Query,
	}

	if r.State != "" {
		result.State = new(r.State)
	}

	if r.Severity != "" {
		result.Severity = new(r.Severity)
	}

	if r.Duration != 0 {
		result.Duration = new(r.Duration)
	}

	if r.RawAlert != nil {
		result.Type = prometheusConstant.AlertType
		evaluated(
			&result,
			r.RawAlert.LastEvaluation,
			r.RawAlert.EvaluationTime,
			r.RawAlert.LastError,
		)
		var alerts []server.RuleAlert

		for _, a := range r.RawAlert.Alerts {
			v := server.RuleAlert{
				State:    string(a.State),
				ActiveAt: a.ActiveAt.Format(time.RFC3339),
				Value:    a.Value,
			}

			if m := labelSetToMap(a.Labels); m != nil {
				v.Labels = &m
			}

			if m := labelSetToMap(a.Annotations); m != nil {
				v.Annotations = &m
			}

			alerts = append(alerts, v)
		}

		if len(alerts) > 0 {
			result.Alerts = &alerts
		}
	} else if r.RawRecord != nil {
		result.Type = prometheusConstant.RecordType
		evaluated(
			&result,
			r.RawRecord.LastEvaluation,
			r.RawRecord.EvaluationTime,
			r.RawRecord.LastError,
		)
	}

	return result
}
