package alert_check

import (
	"fmt"
	"github.com/docker/go-units"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/console/status"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"maps"
	"slices"
	"time"
)

func line(
	a client.Alert,
	f *option.Format,
) string {
	s := status.New(f)

	if f.HasTag(consoleConstant.TagFingerprint) {
		s.String(a.Fingerprint)
	}

	name := a.Name
	severity := a.Severity

	if f.UseColor {
		name = consoleConstant.Yellow("%s", name)

		if slices.Contains(prometheusConstant.RedSeverities, a.Severity) {
			severity = consoleConstant.Red("%s", severity)
		} else if slices.Contains(prometheusConstant.YellowSeverities, a.Severity) {
			severity = consoleConstant.Yellow("%s", severity)
		}
	}

	s.String(name, severity)

	if a.Labels != nil {
		if v := (*a.Labels)[prometheusConstant.InstanceLabel]; v != "" {
			s.String(v)
		}
	}

	if t := started(a.Start); t != nil {
		s.String(fmt.Sprintf("%s ago", units.HumanDuration(time.Since(*t))))
	}

	if a.Link != nil {
		s.DetailLink(*a.Link, "Alert", "")
	}

	if a.Runbook != nil {
		s.DetailLink(*a.Runbook, "Runbook", "Runbook")
	}

	if f.ShowExtended {
		if a.Summary != "" && a.Summary != prometheusConstant.None {
			s.Line("  Summary: %s", a.Summary)
		}

		if a.Labels != nil {
			var labels []string

			for _, k := range slices.Sorted(maps.Keys(*a.Labels)) {
				labels = append(labels, fmt.Sprintf("%s=%s", k, (*a.Labels)[k]))
			}

			s.Line("  Labels: %s", join.Comma(labels))
		}

		if len(a.Receivers) > 0 {
			s.Line("  Receivers: %s", join.Comma(a.Receivers))
		}
	}

	return s.Format()
}
