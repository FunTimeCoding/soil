package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/service_tester"
	"testing"
)

func New(
	t *testing.T,
	option ...service_tester.Option,
) *Server {
	t.Helper()
	result := &Server{Tester: service_tester.New(t, option...), t: t}
	result.option = result.daemonOption()
	result.served = model_context_server.New(t, &result.option.Web)

	return result
}
