package constant

import prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"

var ParsedLabels = []string{
	prometheusConstant.AlertnameLabel,
	prometheusConstant.SeverityLabel,
	prometheusConstant.SummaryLabel,
	prometheusConstant.MessageLabel,
	prometheusConstant.PrometheusLabel,
}
