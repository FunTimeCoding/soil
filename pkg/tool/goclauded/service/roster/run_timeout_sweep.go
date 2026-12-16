package roster

import "context"

func (s *Service) RunTimeoutSweep(context.Context) []error {
	result := s.sweepInactivity()
	result = append(result, s.sweepCompleteTimeout()...)
	s.sweepCallsignRelease()
	s.cleanupQueue()

	return append(result, s.sweepEmptySessions()...)
}
