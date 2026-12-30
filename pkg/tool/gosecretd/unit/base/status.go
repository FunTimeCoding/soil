package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"strings"
)

func (s *Server) Status(
	method string,
	path string,
	token string,
	body string,
) int {
	s.t.Helper()
	v := s.Served()
	q, e := http.NewRequestWithContext(
		s.t.Context(),
		method,
		v.Address(path),
		strings.NewReader(body),
	)
	assert.NoError(s.t, e)
	web.Bearer(q, token)
	q.Header.Set(webConstant.ContentTypeHeader, webConstant.Object)
	r, f := v.Client().Do(q)
	assert.NoError(s.t, f)
	errors.PanicClose(r.Body)

	return r.StatusCode
}
