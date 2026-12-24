package transcript

import "context"

func (s *Service) BackfillSessions(x context.Context) error {
	sessions, e := s.store.UnenrichedSessions(x)

	if e != nil {
		return e
	}

	for _, v := range sessions {
		if f := s.RefreshCached(x, v.Identifier); f != nil {
			s.reporter.CaptureException(f)
		}
	}

	return nil
}
