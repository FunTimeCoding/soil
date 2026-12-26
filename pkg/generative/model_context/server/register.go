package server

import (
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
)

func (s *Server) register(
	g *guard.Mux,
	pattern string,
	h http.Handler,
) {
	limited := crossOriginMiddleware(limitWrites(h))

	if s.openAuthentication {
		g.ChallengedMount(pattern, limited, s.challenge())

		return
	}

	g.TokenMount(pattern, limited)
}
