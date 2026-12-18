package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
)

func (s *Server) Send(
	target string,
	values url.Values,
) (int, string) {
	s.t.Helper()
	v := s.Served()
	q := v.Target(target).WithHeader(webConstant.ExtendedRequestHeader, "true")

	if values != nil {
		q.WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(values.Encode()))
	}

	r, e := v.Requester(s.t).Exchange(s.t.Context(), q)
	assert.FatalOnError(s.t, e)
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(s.t, f)

	return r.StatusCode, string(b)
}
