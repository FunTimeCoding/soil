package service

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/outcome"

func (s *Service) Record() (*outcome.Outcome, error) {
	now := s.clock()
	s.lastPoll.Store(now)
	defer s.notifier.NotifyDebounced()
	alerts, e := s.activeAlerts()

	if e != nil {
		return nil, e
	}

	return s.recorder.Observe("", alerts, now)
}
