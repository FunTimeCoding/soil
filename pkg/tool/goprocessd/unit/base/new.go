package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"testing"
)

func New(
	t *testing.T,
	procfile string,
) *Server {
	t.Helper()
	result := &Server{Reporter: memory.New(), procfile: procfile, t: t}
	result.option = result.daemonOption()
	result.served = model_context_server.New(t, &result.option.Web)

	return result
}
