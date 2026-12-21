package process_supervisor

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"
)

func (s *Supervisor) spawn(p *child_process.Process) error {
	y, running := s.scope.Context()

	if !running {
		return unavailable.Format(constant.NotRunning)
	}

	s.countMutex.Lock()
	s.running++
	s.countMutex.Unlock()

	if p.Spawn(context.WithoutCancel(y), s.environment.Build(), s.processExited) {
		return nil
	}

	s.countMutex.Lock()
	s.running--
	s.countMutex.Unlock()

	return nil
}
