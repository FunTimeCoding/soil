package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"

func (s *Service) PlaceDependencies(
	kind string,
	name string,
) ([]*dependency.Dependency, error) {
	return s.store.PlaceDependencies(kind, name)
}
