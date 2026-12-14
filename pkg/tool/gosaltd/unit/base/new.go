package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/service_tester"
	"testing"
)

func New(
	t *testing.T,
	o ...service_tester.Option,
) *Server {
	t.Helper()
	result := &Server{Tester: service_tester.New(t, o...), t: t}
	result.option = result.DaemonOption()
	result.served = model_context_server.New(t, &result.option.Web)

	return result
}
