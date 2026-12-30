package guard

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/route"
	"net/http"
)

func New(
	m *http.ServeMux,
	tokens []string,
) *Mux {
	result := &Mux{mux: m, tokens: tokens}

	if len(tokens) > 0 {
		m.HandleFunc(
			route.Get(constant.ReachablePath),
			func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				result.pass(w, q, result.accounts, reachable)
			},
		)
	}

	return result
}
