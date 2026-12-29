package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
)

func (s *Server) Page(path string) (int, string) {
	s.t.Helper()
	v := s.Served()
	r, e := v.Requester(s.t).Exchange(
		s.t.Context(),
		v.Target(path).HaltRedirects(),
	)
	assert.NoError(s.t, e)
	defer errors.LogClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.NoError(s.t, f)

	return r.StatusCode, string(b)
}
