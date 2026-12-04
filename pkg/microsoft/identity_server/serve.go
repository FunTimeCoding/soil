package identity_server

import (
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
	"net/http"
)

func (s *Server) serve(
	w http.ResponseWriter,
	r *http.Request,
) {
	switch r.URL.Path {
	case route(constant.DiscoveryPath):
		s.discovery(w)
	case route(constant.AuthorizePath):
		s.authorize(w, r)
	case route(constant.TokenPath):
		s.token(w, r)
	case route(constant.KeysPath):
		s.keys(w)
	case route(constant.LogoutPath):
		s.logout(w, r)
	default:
		http.NotFound(w, r)
	}
}
