package log_convert

import "github.com/funtimecoding/soil/pkg/generative/model_context/paginate"

func SeriesResult(
	v []map[string]string,
	limit int,
	offset int,
) *SlimSeriesResult {
	if v == nil {
		v = []map[string]string{}
	}

	return &SlimSeriesResult{
		Series: paginate.Slice(v, limit, offset),
		Total:  len(v),
	}
}
