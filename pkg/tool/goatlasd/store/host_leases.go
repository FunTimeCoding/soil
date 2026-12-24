package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
)

func (s *Store) HostLeases(
	x context.Context,
	kind string,
	name string,
) ([]*lease.Lease, error) {
	var result []*lease.Lease

	return result, s.mapper.WithContext(x).Order(constant.LeaseOrder).Where(
		constant.HostKindCondition,
		kind,
	).Where(constant.HostCondition, name).Find(&result).Error
}
