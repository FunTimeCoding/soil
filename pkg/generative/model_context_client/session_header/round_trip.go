package session_header

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (t Transport) RoundTrip(q *http.Request) (*http.Response, error) {
	q = q.Clone(q.Context())
	q.Header.Set(webConstant.ClaudeSessionHeader, t.Callsign)

	return t.Base.RoundTrip(q)
}
