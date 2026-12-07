package guard

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (g *Mux) Token(
	pattern string,
	serve http.HandlerFunc,
) {
	g.requireTokens(pattern)
	g.mux.HandleFunc(
		pattern,
		func(
			w http.ResponseWriter,
			q *http.Request,
		) {
			authorized, okay := g.authorize(q)

			if !okay {
				http.Error(w, constant.Unauthorized, http.StatusUnauthorized)

				return
			}

			serve(w, authorized)
		},
	)
}
