package unit

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/option"
	"testing"
)

func TestGuard(t *testing.T) {
	d := service_tester.New(t).Daemon()
	s := model_context_server.New(
		t,
		option.New(""),
		model_context_server.WithAuthentication(),
	)
	s.Serve(
		func(g *guard.Mux) {
			d.Mount(g)
		},
	)
	defer s.Close()
	s.VerifyBase(t)
	s.VerifyFavicon(t)
	s.VerifyLogin(t)
}
