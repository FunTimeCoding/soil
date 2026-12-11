package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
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

	return result
}
