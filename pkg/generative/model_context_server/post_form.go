package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
	"testing"
)

func (s *Server) PostForm(
	t *testing.T,
	path string,
	values url.Values,
) *url.URL {
	t.Helper()
	r, e := s.Requester(t).Exchange(
		t.Context(),
		s.Target(path).
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(values.Encode())).
			HaltRedirects(),
	)
	assert.NoError(t, e)
	defer errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusSeeOther, r.StatusCode)
	result, f := r.Location()
	assert.NoError(t, f)

	return result
}
