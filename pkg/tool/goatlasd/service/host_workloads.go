package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"

func (s *Service) HostWorkloads(
	kind string,
	name string,
) ([]*workload.Workload, error) {
	return s.store.HostWorkloads(kind, name)
}
