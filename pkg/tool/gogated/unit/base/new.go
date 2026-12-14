package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"path/filepath"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Server {
	t.Helper()
	result := &Server{
		Reporter:    memory.New(),
		litePath:    filepath.Join(t.TempDir(), "gogated.db"),
		certificate: certificate_tester.New(t),
		t:           t,
	}

	for _, f := range o {
		f(result)
	}

	result.option = result.daemonOption()
	result.served = model_context_server.New(
		t,
		&result.option.Web,
		model_context_server.WithListener(result.listener),
		model_context_server.WithSecure(result.certificate),
	)

	return result
}
