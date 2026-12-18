package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store/result"
)

func (s *Store) Hosts() ([]*result.Host, error) {
	var v []*result.Host

	return v, s.mapper.Model(workload.Stub()).Select(
		constant.HostSelect,
	).Group(constant.HostGroup).Order(constant.HostOrder).Scan(&v).Error
}
