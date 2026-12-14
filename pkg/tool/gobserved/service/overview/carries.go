package overview

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/alertmanager/api/v2/models"
	"github.com/prometheus/common/model"
)

func carries(
	labels models.LabelSet,
	m model.Metric,
) bool {
	for k, v := range m {
		if k == model.MetricNameLabel || k == prometheusConstant.AlertStateLabel {
			continue
		}

		if labels[string(k)] != string(v) {
			return false
		}
	}

	return true
}
