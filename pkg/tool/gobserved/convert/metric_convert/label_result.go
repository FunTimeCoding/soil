package metric_convert

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/paginate"
	"github.com/funtimecoding/soil/pkg/prometheus/label_result"
)

func LabelResult(
	r *label_result.Result,
	limit int,
	offset int,
) *SlimLabelResult {
	return &SlimLabelResult{
		Values:   paginate.Slice(r.Values, limit, offset),
		Total:    len(r.Values),
		Warnings: r.Warnings,
		Notices:  r.Notices,
	}
}
