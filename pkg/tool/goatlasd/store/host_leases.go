package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
)

func (s *Store) HostLeases(
	kind string,
	name string,
) ([]*lease.Lease, error) {
	var result []*lease.Lease

	return result, s.mapper.Order(constant.LeaseOrder).Where(
		constant.HostKindCondition,
		kind,
	).Where(constant.HostCondition, name).Find(&result).Error
}
