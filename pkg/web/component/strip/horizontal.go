package strip

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"time"
)

func (s *Strip) horizontal(at time.Time) float64 {
	if at.Before(s.start) {
		at = s.start
	}

	if at.After(s.end) {
		at = s.end
	}

	width := constant.StripViewWidth - 2*constant.StripMargin

	return constant.StripMargin +
		at.Sub(s.start).Seconds()/s.end.Sub(s.start).Seconds()*width
}
