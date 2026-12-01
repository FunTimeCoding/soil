package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"testing"
)

func (s *Server) Body(
	t *testing.T,
	target string,
) string {
	t.Helper()
	r := s.exchange(t, s.UnsignedRequester(t), s.Target(target))
	defer errors.PanicClose(r.Body)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(t, f)

	return string(b)
}
