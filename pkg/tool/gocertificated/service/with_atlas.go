package service

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
)

func (s *Service) WithAtlas(
	c face.Client,
	g *peer.Guard,
) *Service {
	s.atlas = c
	s.atlasGuard = g

	return s
}
