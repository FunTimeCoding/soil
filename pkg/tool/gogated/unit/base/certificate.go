package base

import "github.com/funtimecoding/soil/pkg/web/certificate_tester"

func (s *Server) Certificate() *certificate_tester.Certificate {
	return s.certificate
}
