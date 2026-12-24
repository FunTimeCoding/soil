package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store/result"
)

func (s *Store) Hosts(x context.Context) ([]*result.Host, error) {
	var v []*result.Host

	return v, s.mapper.WithContext(x).Model(workload.Stub()).Select(
		constant.HostSelect,
	).Group(constant.HostGroup).Order(constant.HostOrder).Scan(&v).Error
}
