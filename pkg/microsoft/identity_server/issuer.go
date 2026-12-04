package identity_server

import "github.com/funtimecoding/soil/pkg/microsoft/constant"

func (s *Server) Issuer() string {
	return s.address(constant.IssuerPath)
}
