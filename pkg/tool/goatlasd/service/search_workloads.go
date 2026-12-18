package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"

func (s *Service) SearchWorkloads(name string) ([]*workload.Workload, error) {
	return s.store.SearchWorkloads(name)
}
