package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"testing"
)

func New(
	t *testing.T,
	o ...service_tester.Option,
) *Server {
	t.Helper()
	v := service_tester.New(t, o...)

	return &Server{
		Tester: v,
		served: model_context_server.New(
			t,
			v.Web(),
			model_context_server.WithAuthentication(),
		),
		t: t,
	}
}
