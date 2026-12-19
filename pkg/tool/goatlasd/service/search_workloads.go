package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func (s *Service) SearchWorkloads(name string) ([]*workload.Workload, error) {
	if name == "" {
		return nil, validation.New(constant.SearchNameMissing)
	}

	return s.store.SearchWorkloads(name)
}
