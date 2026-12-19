package connection_supervisor

import "github.com/funtimecoding/soil/pkg/peer/constant"

func (s *Supervisor) session() bool {
	e := s.connection.Open(s.context)
	s.count(e)
	s.outages.Handle(s.name, e, s.edge, s.refusal)

	if e != nil {
		return false
	}

	defer s.connection.Close()

	if s.context.Err() != nil {
		return true
	}

	reason := constant.ClosedReason

	if f := s.serve(); f != nil {
		reason = f.Error()
	}

	if s.context.Err() != nil {
		return true
	}

	if x := s.outages.Fail(s.name, reason); x != nil {
		s.edge(x)
	}

	return true
}
