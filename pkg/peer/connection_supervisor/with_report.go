package connection_supervisor

import "github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"

func (s *Supervisor) WithReport(
	crossed func(*outage_edge.Edge),
	refused func(error),
) *Supervisor {
	s.edge = crossed
	s.refusal = refused

	return s
}
