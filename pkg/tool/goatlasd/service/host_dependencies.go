package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func (s *Service) HostDependencies(
	x context.Context,
	kind string,
	name string,
) ([]*dependency.Dependency, error) {
	return s.store.HostDependencies(x, kind, name)
}
