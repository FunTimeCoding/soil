package alert_chart

import (
	"github.com/funtimecoding/soil/pkg/prometheus/comparison"
	"time"
)

func New(
	c *comparison.Comparison,
	start time.Time,
	end time.Time,
) *Chart {
	return &Chart{Comparison: c, Start: start, End: end}
}
