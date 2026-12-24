package transcript

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) CheckConsistency(x context.Context) error {
	databaseSessions, e := s.store.AllSessions(x, 0, 0)

	if e != nil {
		return e
	}

	databaseSet := make(map[string]bool, len(databaseSessions))

	for _, i := range databaseSessions {
		databaseSet[i.Identifier] = true
	}

	for _, identifier := range s.cache.Keys() {
		if databaseSet[identifier] {
			continue
		}

		if f := s.store.CreateDiscovered(x, identifier); f != nil {
			s.reporter.CaptureException(f)

			continue
		}

		if g := s.RefreshCached(x, identifier); g != nil {
			s.reporter.CaptureException(g)
		}

		s.logger.Structured(
			"consistency_discovered",
			constant.Identifier,
			identifier,
		)
	}

	return nil
}
