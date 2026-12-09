package claude_session

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (a *Authorizer) Authorize(r *http.Request) error {
	if e := a.inner.Authorize(r); e != nil {
		return e
	}

	r.Header.Set(constant.ClaudeSessionHeader, a.callsign)

	return nil
}
