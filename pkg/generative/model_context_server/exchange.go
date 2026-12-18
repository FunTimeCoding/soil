package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
	"testing"
)

func (s *Server) exchange(
	t *testing.T,
	r *requester.Requester,
	q *request.Request,
) *http.Response {
	t.Helper()
	result, e := r.Exchange(t.Context(), q)
	assert.FatalOnError(t, e)

	return result
}
