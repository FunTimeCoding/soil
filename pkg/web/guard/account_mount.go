package guard

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"net/http"
)

func (g *Mux) AccountMount(
	pattern string,
	v face.TokenVerifier,
	serve http.Handler,
) {
	g.requireTokens(pattern)
	g.accounts = append(g.accounts, v)
	g.mux.HandleFunc(
		pattern,
		func(
			w http.ResponseWriter,
			q *http.Request,
		) {
			g.pass(w, q, []face.TokenVerifier{v}, serve.ServeHTTP)
		},
	)
}
