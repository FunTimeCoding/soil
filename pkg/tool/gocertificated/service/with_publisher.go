package service

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/external/repository_publisher"
)

func (s *Service) WithPublisher(
	p *repository_publisher.Publisher,
	g *peer.Guard,
) *Service {
	s.publisher = p
	s.publisherGuard = g

	return s
}
