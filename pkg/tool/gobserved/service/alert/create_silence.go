package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/prometheus/alertmanager/pkg/labels"
	"time"
)

func (s *Service) CreateSilence(
	x context.Context,
	instance string,
	alert string,
	narrow labels.Matchers,
	comment string,
	d time.Duration,
) (string, error) {
	r, e := s.rules(x, instance)

	if e != nil {
		return "", e
	}

	return guarded(
		s,
		x,
		instance,
		func(c face.AlertmanagerClient) (string, error) {
			return c.SetMatcherSilence(
				x,
				alert,
				narrow,
				s.author(x),
				comment,
				d,
				r,
			)
		},
	)
}
