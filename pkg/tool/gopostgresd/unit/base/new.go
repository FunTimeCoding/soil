package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/service_tester"
	"testing"
)

func New(
	t *testing.T,
	option ...service_tester.Option,
) *Server {
	t.Helper()
	result := &Server{
		Tester:          service_tester.New(t, option...),
		BackupDirectory: t.TempDir(),
		t:               t,
	}
	result.option = result.daemonOption()
	result.served = model_context_server.New(
		t,
		&result.option.Web,
		model_context_server.WithAuthentication(),
	)

	return result
}
