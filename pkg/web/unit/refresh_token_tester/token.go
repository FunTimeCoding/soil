package refresh_token_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
	"net/http"
	"strings"
)

func (o *Tester) Token(a *refresh_token.Authorizer) (string, error) {
	o.t.Helper()
	r, e := http.NewRequest(http.MethodGet, "http://bravo.test", nil)
	assert.FatalOnError(o.t, e)

	if f := a.Authorize(r); f != nil {
		return "", f
	}

	result, _ := strings.CutPrefix(
		r.Header.Get(constant.AuthorizationHeader),
		key_value.Space(constant.Bearer, ""),
	)

	return result, nil
}
