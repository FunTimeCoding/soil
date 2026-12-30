package guard

import (
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"net/http"
	"strings"
)

func admit(
	q *http.Request,
	v face.TokenVerifier,
) (*http.Request, bool) {
	token, found := strings.CutPrefix(
		q.Header.Get(constant.AuthorizationHeader),
		key_value.Space(constant.Bearer, ""),
	)

	if !found || token == "" {
		return q, false
	}

	a, e := v.Verify(q.Context(), token)

	if e != nil {
		return q, false
	}

	return WithPrincipal(q, a), true
}
