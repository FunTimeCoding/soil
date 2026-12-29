package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
)

func (s *Service) RequestReport(
	x context.Context,
	identifier uint,
) error {
	r, e := s.store.Raid(x, identifier)

	if e != nil {
		return e
	}

	if r.Running {
		return conflict.Format("%s is still running", r.Name)
	}

	_, available, f := s.raidLogs(x, identifier)

	if f != nil {
		return f
	}

	if !available {
		return conflict.Format("the detailed logs of %s are gone", r.Name)
	}

	if g := s.store.RequestReport(x, identifier, s.clock()); g != nil {
		return g
	}

	s.signalReport()

	return nil
}
