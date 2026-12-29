package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
)

func (s *Server) Press(path string) int {
	s.t.Helper()
	v := s.Served()
	r, e := v.Requester(s.t).Exchange(
		s.t.Context(),
		v.Target(path).WithMethod(http.MethodPost).HaltRedirects(),
	)
	assert.NoError(s.t, e)
	defer errors.LogClose(r.Body)

	return r.StatusCode
}
