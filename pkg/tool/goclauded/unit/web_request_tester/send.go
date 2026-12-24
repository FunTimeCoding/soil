package web_request_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
	"testing"
)

func Send(
	t *testing.T,
	s *base.Server,
	target string,
	values url.Values,
) (int, string) {
	t.Helper()
	q := s.ContextServer.Target(target).
		WithHeader(webConstant.ExtendedRequestHeader, "true")

	if values != nil {
		q.WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(values.Encode()))
	}

	r, e := s.ContextServer.UnsignedRequester(t).Exchange(t.Context(), q)
	assert.NoError(t, e)
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.NoError(t, f)

	return r.StatusCode, string(b)
}
