package alert_chart

import (
	"github.com/funtimecoding/soil/pkg/prometheus/comparison"
	"github.com/prometheus/common/model"
	"time"
)

type Chart struct {
	Comparison *comparison.Comparison
	Left       []*model.SampleStream
	Right      []*model.SampleStream
	Start      time.Time
	End        time.Time
}
