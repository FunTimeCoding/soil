package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
)

func (s *Service) HostLeases(
	x context.Context,
	kind string,
	name string,
) ([]*lease.Lease, error) {
	return s.store.HostLeases(x, kind, name)
}
