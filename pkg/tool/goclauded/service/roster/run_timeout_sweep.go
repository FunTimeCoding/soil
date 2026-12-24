package roster

import "context"

func (s *Service) RunTimeoutSweep(x context.Context) []error {
	result := s.sweepInactivity(x)
	result = append(result, s.sweepCompleteTimeout(x)...)

	if e := s.sweepCallsignRelease(x); e != nil {
		result = append(result, e)
	}

	result = append(result, s.cleanupQueue(x)...)

	return append(result, s.sweepEmptySessions(x)...)
}
