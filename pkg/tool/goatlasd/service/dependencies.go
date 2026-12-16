package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"

func (s *Service) Dependencies() ([]*dependency.Dependency, error) {
	return s.store.Dependencies()
}
