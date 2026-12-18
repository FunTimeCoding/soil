package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"

func (s *Service) HostDependencies(
	kind string,
	name string,
) ([]*dependency.Dependency, error) {
	return s.store.HostDependencies(kind, name)
}
