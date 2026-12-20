package convert

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/score_minimum"

func Minimum(v *float64) score_minimum.Minimum {
	if v == nil {
		return 0
	}

	return score_minimum.Minimum(*v)
}
