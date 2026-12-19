package log_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/label_result"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
)

func LabelResult(
	v []string,
	limit int,
	offset int,
) *metric_convert.SlimLabelResult {
	if v == nil {
		v = []string{}
	}

	return metric_convert.LabelResult(
		label_result.New(v, nil, nil),
		limit,
		offset,
	)
}
