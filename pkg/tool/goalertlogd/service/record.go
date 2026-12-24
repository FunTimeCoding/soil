package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/outcome"
)

func (s *Service) Record(x context.Context) (*outcome.Outcome, error) {
	now := s.clock()
	s.lastPoll.Store(now)
	defer s.notifier.NotifyDebounced()
	alerts, e := s.activeAlerts(x)

	if e != nil {
		return nil, e
	}

	return s.recorder.Observe(x, "", alerts, now)
}
