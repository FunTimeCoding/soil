package service

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
)

func (s *Service) Leases(f *lease_filter.Filter) ([]*lease.Lease, error) {
	return s.store.Leases(f)
}
