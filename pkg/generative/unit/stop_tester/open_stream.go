package stop_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Tester) OpenStream(
	path string,
	session string,
) *http.Response {
	s.t.Helper()
	q := s.served.Target(path).
		WithHeader(webConstant.AcceptHeader, webConstant.EventStream)

	if session != "" {
		q.WithHeader(webConstant.SessionIdentifierHeader, session)
	}

	result, e := s.served.Requester(s.t).Exchange(s.t.Context(), q)
	assert.FatalOnError(s.t, e)
	assert.Integer(s.t, http.StatusOK, result.StatusCode)

	return result
}
