package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func (s *Service) HostWorkloads(
	x context.Context,
	kind string,
	name string,
) ([]*workload.Workload, error) {
	return s.store.HostWorkloads(x, kind, name)
}
