package overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"slices"
)

func (s *Service) Refresh(x context.Context) []error {
	result := overview.New()
	result.Read = true
	var errs []error

	for _, i := range s.instances {
		v, e := s.alert.Firing(x, i)

		if e != nil {
			result.Down = append(result.Down, i)
			errs = append(errs, e)

			continue
		}

		result.Alerts = append(result.Alerts, v...)
	}

	sortAlerts(result.Alerts)
	s.mutex.Lock()
	previous := s.current
	s.current = result
	s.mutex.Unlock()

	if !previous.Read ||
		!slices.Equal(previous.Down, result.Down) ||
		!slices.EqualFunc(previous.Alerts, result.Alerts, sameAlert) {
		s.notifier.NotifyDebounced()
	}

	return errs
}
