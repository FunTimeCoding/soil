package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/github/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/strings/join"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestTokenStaysWithGitHubAcrossRedirect(t *testing.T) {
	elsewhere := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"login":"alfa"}`),
	)
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusFound),
		upstream_server.WithHeader(
			http.Header{"Location": {join.Empty(elsewhere.URL, "/user")}},
		),
	)
	_, e := client_tester.New(t, s.URL).User(t.Context())
	assert.FatalOnError(t, e)
	assert.String(
		t,
		"Bearer token",
		s.Last().Header.Get(webConstant.AuthorizationHeader),
	)
	assert.String(
		t,
		"",
		elsewhere.Last().Header.Get(webConstant.AuthorizationHeader),
	)
}
