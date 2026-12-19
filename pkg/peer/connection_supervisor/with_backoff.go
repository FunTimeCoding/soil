package connection_supervisor

import "time"

func (s *Supervisor) WithBackoff(
	minimum time.Duration,
	maximum time.Duration,
) *Supervisor {
	s.minimum = minimum
	s.maximum = maximum

	return s
}
