package relying_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (s *Server) Exchange(q *request.Request) *http.Response {
	s.t.Helper()
	result, e := s.served.UnsignedRequester(s.t).Exchange(
		s.t.Context(),
		q.HaltRedirects(),
	)
	assert.FatalOnError(s.t, e)

	return result
}
