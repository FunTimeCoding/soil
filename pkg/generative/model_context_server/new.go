package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/web/authorization/authorization_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/option"
	"testing"
)

func New(
	t *testing.T,
	setup func(*guard.Mux),
	o ...Option,
) *Server {
	t.Helper()
	result := &Server{}

	for _, f := range o {
		f(result)
	}

	w := option.New("", constant.ModelContextTestToken)

	if result.signOn {
		var port int
		port, result.listener = result.claim()
		t.Cleanup(result.release)
		callback := locator.New(webConstant.Localhost).
			Insecure().
			Port(port).
			Path(webConstant.CallbackPath).
			String()
		result.signer = authorization_tester.Client(t, callback)
		result.User = authorization_tester.User()
		w.Authorization = func() *client.Client {
			return authorization_tester.Client(t, callback)
		}
	}

	serve(t, result, w, setup)
	t.Cleanup(result.Close)

	return result
}
