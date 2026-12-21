package process_supervisor

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Supervisor) Close() {
	s.scope.Cancel()
	errors.Panic(s.stopAll())
}
