package service

import (
	"context"
	"slices"
)

func (s *Service) RefreshStaleRequests(x context.Context) []error {
	var failures []error
	before := s.StaleRequests()

	for _, i := range s.inventory.Instances {
		requests, e := s.openRequests(x, i.Name)
		s.mutex.Lock()

		if e != nil {
			failures = append(failures, e)
			s.openFailure[i.Name] = e.Error()
		} else {
			delete(s.openFailure, i.Name)
			s.open[i.Name] = requests
		}

		s.mutex.Unlock()
	}

	if !slices.EqualFunc(before, s.StaleRequests(), sameRequest) {
		s.notifier.NotifyDebounced()
	}

	return failures
}
