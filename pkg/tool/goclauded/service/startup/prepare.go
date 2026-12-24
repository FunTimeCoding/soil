package startup

import "context"

func (s *Service) Prepare(x context.Context) []error {
	s.transcript.Sweep()
	var result []error

	if e := s.transcript.PopulateCache(x); e != nil {
		result = append(result, e)
	}

	if f := s.transcript.BackfillSessions(x); f != nil {
		result = append(result, f)
	}

	if g := s.transcript.CheckConsistency(x); g != nil {
		result = append(result, g)
	}

	return result
}
