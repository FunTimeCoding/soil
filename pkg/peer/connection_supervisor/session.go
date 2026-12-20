package connection_supervisor

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer/constant"
)

func (s *Supervisor) session(y context.Context) bool {
	e := s.connection.Open(y)
	s.count(e)
	s.outages.Handle(s.name, e, s.edge, s.refusal)

	if e != nil {
		return false
	}

	defer s.connection.Close()

	if y.Err() != nil {
		return true
	}

	reason := constant.ClosedReason

	if f := s.serve(y); f != nil {
		reason = f.Error()
	}

	if y.Err() != nil {
		return true
	}

	if x := s.outages.Fail(s.name, reason); x != nil {
		s.edge(x)
	}

	return true
}
