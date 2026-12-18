package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"net/http"
)

func (s *Server) Page(path string) string {
	s.t.Helper()
	v := s.Served()
	r, e := v.Requester(s.t).Exchange(s.t.Context(), v.Target(path))
	assert.FatalOnError(s.t, e)
	defer errors.PanicClose(r.Body)
	assert.Integer(s.t, http.StatusOK, r.StatusCode)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(s.t, f)

	return string(b)
}
