package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
)

func (s *Server) Submit(
	path string,
	values url.Values,
) string {
	s.t.Helper()
	v := s.Served()
	r, e := v.Requester(s.t).Exchange(
		s.t.Context(),
		v.Target(path).
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(values.Encode())),
	)
	assert.FatalOnError(s.t, e)
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(s.t, f)

	return string(b)
}
