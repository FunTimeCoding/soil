package stop_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	mark "github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/generative/model_context/server"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/identity"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	m := mark.New(identity.Example(), memory.New()).Server()
	t.Cleanup(func() { errors.PanicClose(m) })
	s := model_context_server.New(
		t,
		option.New(""),
		model_context_server.WithShutdownTimeout(
			webConstant.ShutdownTestTimeout,
		),
	)
	s.Serve(
		func(g *guard.Mux) {
			server.New(m).Setup(g)
		},
	)

	return &Tester{t: t, served: s}
}
