package selection_filter

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/score_minimum"

func (f *Filter) Fallback(
	minimum float64,
	floors []float64,
) *Filter {
	f.fallback = score_minimum.Minimum(minimum)
	f.floors = floors

	return f
}
