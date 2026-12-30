package service

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
)

func (s *Service) WithVault(
	c face.Client,
	g *peer.Guard,
	authority string,
) *Service {
	s.vault = c
	s.vaultGuard = g
	s.vaultAuthority = authority

	return s
}
