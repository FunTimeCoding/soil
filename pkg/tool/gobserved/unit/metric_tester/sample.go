package metric_tester

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/common/model"
)

func sample(
	job string,
	namespace string,
	name string,
) *model.Sample {
	m := model.Metric{
		prometheusConstant.JobLabel: model.LabelValue(job),
		prometheusConstant.Name:     model.LabelValue(name),
	}

	if namespace != "" {
		m[prometheusConstant.NamespaceLabel] = model.LabelValue(namespace)
	}

	return &model.Sample{Metric: m, Value: 1}
}
