package alert_page

import (
	"fmt"
	"github.com/docker/go-units"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/strings/join"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/web/component/fact"
	"maps"
	"slices"
	"time"
)

func alertFacts(
	a *alert.Alert,
	r *rule.Rule,
	now time.Time,
) *fact.Fact {
	result := fact.New().Section("Alert").
		Row("State", a.State).
		Row("Severity", a.Severity)

	if a.Start != nil {
		result.Row(
			"Since",
			fmt.Sprintf(
				"%s · %s",
				soilTime.FormatCompact(*a.Start),
				units.HumanDuration(now.Sub(*a.Start)),
			),
		)
	}

	if a.Summary != "" && a.Summary != prometheusConstant.None {
		result.Row("Summary", a.Summary)
	}

	labels := map[string]string{}

	if a.Raw != nil {
		maps.Copy(labels, a.Raw.Labels)

		if d := a.Raw.Annotations[prometheusConstant.DescriptionKey]; d != "" {
			result.Row("Description", d)
		}
	}

	if len(a.Receivers) > 0 {
		result.Row("Receivers", join.CommaSpace(a.Receivers))
	}

	if v := a.SilencedBy(); len(v) > 0 {
		result.Row("Silenced by", join.CommaSpace(v))
	}

	if v := a.InhibitedBy(); len(v) > 0 {
		result.Row("Inhibited by", join.CommaSpace(v))
	}

	result.Section("Labels")

	for _, k := range slices.Sorted(maps.Keys(labels)) {
		result.Row(k, labels[k])
	}

	return ruleFacts(result, a, r)
}
