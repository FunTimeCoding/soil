package guard

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"net/http"
)

func (g *Mux) pass(
	w http.ResponseWriter,
	q *http.Request,
	accounts []face.TokenVerifier,
	serve http.HandlerFunc,
) {
	if authorized, okay := g.authorize(q); okay {
		serve(w, authorized)

		return
	}

	for _, v := range accounts {
		if admitted, okay := admit(q, v); okay {
			serve(w, admitted)

			return
		}
	}

	http.Error(w, constant.Unauthorized, http.StatusUnauthorized)
}
