package connection_supervisor

import "context"

func (s *Supervisor) Start(x context.Context) {
	s.started.Do(func() { go s.loop(s.scope.Open(x)) })
}
