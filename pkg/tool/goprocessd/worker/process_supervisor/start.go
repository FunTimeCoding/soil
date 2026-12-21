package process_supervisor

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Supervisor) Start(x context.Context) {
	y := s.scope.Open(x)

	if e := s.environment.Load(y, s.envrcPath); e != nil {
		errors.Printf("warning: %s\n", e)
	}

	for _, p := range s.snapshotProcesses() {
		errors.Log(s.spawn(p))
	}
}
