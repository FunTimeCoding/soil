package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Server) Post(
	path string,
	body []byte,
) int {
	s.t.Helper()
	v := s.Served()
	r, e := v.Requester(s.t).Exchange(
		v.RawTarget(path).
			WithMethod(http.MethodPost).
			WithBody(webConstant.Octets, body).
			WithContext(s.t.Context()).
			StopAtRedirect(),
	)
	assert.FatalOnError(s.t, e)
	defer errors.LogClose(r.Body)

	return r.StatusCode
}
