package guard

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (g *Mux) guarded(
	pattern string,
	serve http.HandlerFunc,
	challenge string,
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
				if challenge != "" {
					w.Header().Set(constant.ChallengeHeader, challenge)
				}

				http.Error(w, constant.Unauthorized, http.StatusUnauthorized)

				return
			}

			serve(w, authorized)
		},
	)
}
