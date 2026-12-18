package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
)

func (s *Store) MatchingLeases(
	place string,
	unclaimed bool,
) ([]*lease.Lease, error) {
	var result []*lease.Lease
	m := s.mapper.Order(constant.LeaseOrder)

	if place != "" {
		m = m.Where(constant.HostCondition, place)
	}

	if unclaimed {
		m = m.Where(constant.UnclaimedCondition)
	}

	return result, m.Find(&result).Error
}
