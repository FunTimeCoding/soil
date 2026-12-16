package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"testing"
)

func (s *Server) ExtendedBody(
	t *testing.T,
	target string,
) string {
	t.Helper()
	r := s.exchange(
		t,
		s.UnsignedRequester(t),
		s.Target(target).WithHeader(webConstant.ExtendedRequestHeader, "true"),
	)
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(t, f)

	return string(b)
}
