package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Server) PostEnvelope(body string) int {
	s.t.Helper()
	v := s.Served()
	r, e := v.UnsignedRequester(s.t).Exchange(
		s.t.Context(),
		v.Target("/api/1/envelope/").
			WithMethod(http.MethodPost).
			WithBody(webConstant.Object, []byte(body)),
	)
	assert.NoError(s.t, e)
	defer errors.PanicClose(r.Body)

	return r.StatusCode
}
