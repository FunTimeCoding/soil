package connection_supervisor

import "time"

func (s *Supervisor) loop() {
	defer close(s.done)
	delay := s.minimum

	for s.context.Err() == nil {
		served := false
		s.recovery.Run(func() { served = s.session() })

		if served {
			delay = s.minimum
		}

		select {
		case <-s.context.Done():
			return
		case <-time.After(delay):
		}

		if !served {
			delay = min(delay*2, s.maximum)
		}
	}
}
