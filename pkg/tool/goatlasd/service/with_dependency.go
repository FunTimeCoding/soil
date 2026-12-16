package service

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
)

func (s *Service) WithDependency(
	d face.DependencySource,
	g *peer.Guard,
) *Service {
	s.dependency = d
	s.dependencyGuard = g

	return s
}
