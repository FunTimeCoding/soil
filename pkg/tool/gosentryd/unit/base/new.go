package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Server {
	t.Helper()
	result := &Server{
		Source:   mock_client.New(),
		Reporter: memory.New(),
		t:        t,
	}

	for _, f := range o {
		f(result)
	}

	result.option = result.daemonOption()
	result.served = model_context_server.New(t, &result.option.Web)

	return result
}
