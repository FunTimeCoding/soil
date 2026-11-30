package browser

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
)

func (s *Service) WithCredential(
	c face.Client,
	g *peer.Guard,
	secret string,
) *Service {
	s.credential = c
	s.credentialGuard = g
	s.secret = secret

	return s
}
