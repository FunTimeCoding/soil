package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
)

func (s *Store) Leases(x context.Context, f *lease_filter.Filter) ([]*lease.Lease, error) {
	var result []*lease.Lease
	c := f.Criteria()
	m := s.mapper.WithContext(x).Order(constant.LeaseOrder)

	if c.Host != nil {
		m = m.Where(constant.HostCondition, *c.Host)
	}

	if c.Unclaimed {
		m = m.Where(constant.UnclaimedCondition)
	}

	return result, m.Find(&result).Error
}
