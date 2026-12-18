package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"

func (s *Service) HostLeases(
	kind string,
	name string,
) ([]*lease.Lease, error) {
	return s.store.HostLeases(kind, name)
}
