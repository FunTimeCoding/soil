package connection_supervisor

import (
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/peer/constant"
	"time"
)

func (s *Supervisor) Unavailable() error {
	s.mutex.Lock()
	serving := s.serving
	s.mutex.Unlock()

	if serving {
		return nil
	}

	if down, x := s.outages.Unreachable(s.name); down {
		return unavailable.New(s.name, x.StartTime, x.Reason)
	}

	if detached, x := s.outages.Detached(s.name); detached {
		return unavailable.New(s.name, x.StartTime, x.Reason)
	}

	return unavailable.New(s.name, time.Now(), constant.NotConnectedReason)
}
