package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/alertmanager/api/v2/models"
	"maps"
)

func FiringAlert(
	fingerprint string,
	name string,
	labels map[string]string,
) *alert.Alert {
	result := alert.NewBasic(
		fingerprint,
		name,
		prometheusConstant.WarningSeverity,
		"",
	)
	result.Labels = models.LabelSet{prometheusConstant.AlertnameLabel: name}
	maps.Copy(result.Labels, labels)
	result.Raw = &models.GettableAlert{}
	result.Raw.Labels = maps.Clone(result.Labels)

	return result
}
