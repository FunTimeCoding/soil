package alert_page

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func accent(severity string) string {
	switch severity {
	case prometheusConstant.CriticalSeverity:
		return webConstant.BadColor
	case prometheusConstant.WarningSeverity:
		return webConstant.WarnColor
	default:
		return webConstant.QuietColor
	}
}
