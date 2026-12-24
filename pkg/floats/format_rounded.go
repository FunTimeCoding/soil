package floats

import "github.com/funtimecoding/soil/pkg/math/round"

func FormatRounded(number float64) string {
	return Format(round.Round(number, 1))
}
