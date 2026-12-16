package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	generative "github.com/funtimecoding/soil/pkg/generative/model_context/server"
	"github.com/funtimecoding/soil/pkg/generative/unit/open_server_tester"
	"github.com/funtimecoding/soil/pkg/notation"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/mark3labs/mcp-go/server"
	"net/http"
	"testing"
)

func TestModelContextOpenAuthenticationChallenge(t *testing.T) {
	o := open_server_tester.New(t)

	for _, path := range []string{
		webConstant.ModelContextPath,
		webConstant.EventPath,
	} {
		r := o.Serve(http.MethodPost, path)
		assert.Integer(t, http.StatusUnauthorized, r.Code)
		assert.String(
			t,
			`Bearer resource_metadata="https://charlie.example/.well-known/oauth-protected-resource/mcp"`,
			r.Header().Get(webConstant.ChallengeHeader),
		)
	}
}

func TestModelContextOpenAuthenticationMetadata(t *testing.T) {
	r := open_server_tester.New(t).Serve(
		http.MethodGet,
		"/.well-known/oauth-protected-resource/mcp",
	)
	assert.Integer(t, http.StatusOK, r.Code)
	var m open_server_tester.Metadata
	notation.MustDecode(r.Body.String(), &m, true)
	assert.String(t, "https://charlie.example/mcp", m.Resource)
	assert.Strings(t, []string{"https://gate.example"}, m.AuthorizationServers)
}

func TestModelContextOpenAuthenticationNeedsVerifier(t *testing.T) {
	assert.PanicContains(
		t,
		"without a token verifier",
		func() {
			m := server.NewMCPServer("probe", soil.DefaultVersion)
			defer errors.PanicClose(m)
			generative.New(
				m,
				generative.WithOpenAuthentication(
					constant.FixtureResource,
					constant.FixtureIssuer,
				),
			).Setup(guard.New(http.NewServeMux(), []string{"bravo"}))
		},
	)
}
