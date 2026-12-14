package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/web/authorization/authorization_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"testing"
)

func New(
	t *testing.T,
	w *option.Web,
	o ...Option,
) *Server {
	t.Helper()
	result := &Server{t: t, web: w, pool: stall_client.New().Build()}

	for _, f := range o {
		f(result)
	}

	w.ServiceTokens = []string{constant.ModelContextTestToken}
	w.Authorization = nil

	if result.signOn {
		var port int
		port, result.listener = result.claim()
		t.Cleanup(result.release)
		result.callback = locator.New(webConstant.Localhost).
			Insecure().
			Port(port).
			Path(webConstant.CallbackPath).
			String()
		result.User = authorization_tester.User()
		w.Authorization = func() *client.Client {
			return authorization_tester.Client(t, result.callback)
		}
	}

	t.Cleanup(result.Close)

	return result
}
