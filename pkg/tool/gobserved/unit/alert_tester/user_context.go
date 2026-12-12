package alert_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/http/httptest"
	"testing"
)

func UserContext(
	t *testing.T,
	subject string,
	token string,
) context.Context {
	t.Helper()

	return guard.WithAccessToken(
		guard.WithPrincipal(
			httptest.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				"/",
				nil,
			),
			actor.NewUser(subject),
		),
		token,
	).Context()
}
