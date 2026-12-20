package connection_supervisor

import (
	"context"
	"time"
)

func (s *Supervisor) loop(y context.Context) {
	defer close(s.done)
	delay := s.minimum

	for y.Err() == nil {
		served := false
		s.recovery.Run(func() { served = s.session(y) })

		if served {
			delay = s.minimum
		}

		select {
		case <-y.Done():
			return
		case <-time.After(delay):
		}

		if !served {
			delay = min(delay*2, s.maximum)
		}
	}
}
