package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/web/authorization/authorization_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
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
	result := &Server{t: t, web: w}

	for _, f := range o {
		f(result)
	}

	b := stall_client.New()

	if result.certificate != nil {
		b.Trust(result.certificate.Roots())
	}

	result.pool = b.Build()
	w.ServiceTokens = []string{constant.ModelContextTestToken}
	w.Authorization = nil

	if result.authentication {
		var port int
		port, result.listener = result.claim()
		t.Cleanup(result.release)
		result.callback = result.origin(port).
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
