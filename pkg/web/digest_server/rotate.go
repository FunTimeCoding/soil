package digest_server

import "github.com/funtimecoding/soil/pkg/web/constant"

func (s *Server) Rotate() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.nonce = constant.DigestFixtureSecondNonce
}
