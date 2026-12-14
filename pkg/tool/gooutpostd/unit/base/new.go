package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/web/option"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()

	return &Server{
		Reporter: memory.New(),
		served:   model_context_server.New(t, option.New("")),
		t:        t,
	}
}
