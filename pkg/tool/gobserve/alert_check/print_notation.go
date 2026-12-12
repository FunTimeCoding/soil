package alert_check

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/monitor/report"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/alert_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func printNotation(
	v []client.Alert,
	o *option.Alert,
	t *terminal.Terminal,
) {
	r := report.New()
	var relevant []client.Alert

	for _, e := range v {
		if !o.All && e.Severity == prometheusConstant.InformationSeverity {
			continue
		}

		relevant = append(relevant, e)
	}

	for _, e := range report.Trim(relevant, r, o.All, monitorConstant.GoAlert) {
		s := soil.Warning

		if e.Severity == prometheusConstant.CriticalSeverity {
			s = soil.Critical
		}

		var link string

		if e.Link != nil {
			link = *e.Link
		}

		r.AddItem(
			monitorConstant.GoAlert,
			monitorConstant.GoAlert.StringIdentifier(e.Fingerprint),
			s,
			e.Name,
			link,
			started(e.Start),
		)
	}

	t.Line(r.Encode())
}
