package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"testing"
)

func New(
	t *testing.T,
	source *mock_client.Client,
	o ...Option,
) *Server {
	t.Helper()
	result := &Server{Reporter: memory.New(), source: source, t: t}

	for _, f := range o {
		f(result)
	}

	result.option = result.daemonOption()
	result.served = model_context_server.New(t, &result.option.Web)

	return result
}
