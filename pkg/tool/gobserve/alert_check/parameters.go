package alert_check

import (
	"fmt"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/alert_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func parameters(o *option.Alert) *client.GetAlertsParams {
	result := &client.GetAlertsParams{Instance: &o.Instance}

	if o.All {
		return result
	}

	m := fmt.Sprintf(
		"%s!=%q",
		prometheusConstant.SeverityLabel,
		prometheusConstant.NoneSeverity,
	)

	switch {
	case o.Critical:
		m = fmt.Sprintf(
			"%s=%q",
			prometheusConstant.SeverityLabel,
			prometheusConstant.CriticalSeverity,
		)
	case o.Warning:
		m = fmt.Sprintf(
			"%s=%q",
			prometheusConstant.SeverityLabel,
			prometheusConstant.WarningSeverity,
		)
	case o.Information:
		m = fmt.Sprintf(
			"%s=%q",
			prometheusConstant.SeverityLabel,
			prometheusConstant.InformationSeverity,
		)
	}

	result.Filter = &m

	if !o.Suppressed {
		result.Silenced = new(false)
		result.Inhibited = new(false)
	}

	return result
}
