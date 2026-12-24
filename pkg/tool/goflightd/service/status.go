package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/types/status"
)

func (s *Service) Status(x context.Context) (*status.Status, error) {
	events, e := s.store.EventCount(x)

	if e != nil {
		return nil, e
	}

	snapshots, f := s.store.SnapshotCount(x)

	if f != nil {
		return nil, f
	}

	marks, g := s.store.MarkCount(x)

	if g != nil {
		return nil, g
	}

	last, h := s.store.LastEventTime(x)

	if h != nil {
		return nil, h
	}

	return status.New(events, snapshots, marks, last), nil
}
