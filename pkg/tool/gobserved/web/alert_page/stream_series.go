package alert_page

import (
	"github.com/funtimecoding/soil/pkg/web/component/chart/series"
	"github.com/prometheus/common/model"
)

func streamSeries(
	s *model.SampleStream,
	label string,
	class string,
) *series.Series {
	result := series.New(label, class)

	for _, p := range s.Values {
		result.Add(p.Timestamp.Time(), float64(p.Value))
	}

	return result
}
