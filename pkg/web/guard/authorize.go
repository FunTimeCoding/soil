package guard

import (
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"strings"
)

func (g *Mux) authorize(q *http.Request) (*http.Request, bool) {
	if bearerAuthorized(q, g.tokens) {
		return withCallsign(q), true
	}

	if g.verifier == nil {
		return q, false
	}

	token, found := strings.CutPrefix(
		q.Header.Get(constant.AuthorizationHeader),
		key_value.Space(constant.Bearer, ""),
	)

	if !found || token == "" {
		return q, false
	}

	a, e := g.verifier.Verify(q.Context(), token)

	if e != nil {
		return q, false
	}

	return withCallsign(WithAccessToken(WithPrincipal(q, a), token)), true
}
