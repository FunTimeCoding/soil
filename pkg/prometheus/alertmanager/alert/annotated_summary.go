package alert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/alertmanager/api/v2/models"
)

func annotatedSummary(
	label string,
	annotations models.LabelSet,
) string {
	if label != constant.None {
		return label
	}

	if v := annotations[constant.SummaryKey]; v != "" {
		return v
	}

	return constant.None
}
