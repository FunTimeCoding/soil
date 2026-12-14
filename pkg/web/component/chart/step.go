package chart

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"math"
)

func (c *Chart) step() float64 {
	raw := (c.maximum - c.minimum) / constant.ChartGridTarget

	if raw <= 0 {
		return 1
	}

	magnitude := math.Pow(10, math.Floor(math.Log10(raw)))

	for _, f := range constant.ChartNiceFactors {
		if f*magnitude >= raw {
			return f * magnitude
		}
	}

	return 10 * magnitude
}
