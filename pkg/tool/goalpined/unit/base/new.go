package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/unit/service_tester"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	v := service_tester.New(t)

	return &Server{
		Tester:   v,
		Reporter: memory.New(),
		served:   model_context_server.New(t, &v.Option.Web),
		t:        t,
	}
}
