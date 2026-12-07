package guard

import "github.com/funtimecoding/soil/pkg/web/face"

func (g *Mux) WithVerifier(v face.TokenVerifier) *Mux {
	g.verifier = v

	return g
}
