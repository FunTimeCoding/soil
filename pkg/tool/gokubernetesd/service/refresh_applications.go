package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"maps"
	"slices"
)

func (s *Service) RefreshApplications(x context.Context) []error {
	var failures []error

	for _, name := range slices.Sorted(maps.Keys(s.clusters)) {
		concerns, e := s.unreconciledApplications(x, name)

		if not_configured.Is(e) {
			e = nil
		}

		s.mutex.Lock()

		if e != nil {
			failures = append(failures, e)
			s.uncheckedReason[name] = e.Error()
		} else {
			delete(s.uncheckedReason, name)
			s.unreconciled[name] = concerns
		}

		s.mutex.Unlock()
	}

	return failures
}
