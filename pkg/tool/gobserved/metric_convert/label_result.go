package metric_convert

import "github.com/funtimecoding/soil/pkg/prometheus/label_result"

func LabelResult(r *label_result.Result) *SlimLabelResult {
	return &SlimLabelResult{
		Values:   r.Values,
		Warnings: r.Warnings,
		Notices:  r.Notices,
	}
}
