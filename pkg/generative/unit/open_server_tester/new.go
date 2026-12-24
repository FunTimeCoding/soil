package open_server_tester

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	generative "github.com/funtimecoding/soil/pkg/generative/model_context/server"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/mark3labs/mcp-go/server"
	"net/http"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	m := http.NewServeMux()
	v := access_token.New(
		constant.FixtureIssuer,
		constant.FixtureVerifierAudience,
	)
	t.Cleanup(v.Close)
	s := server.NewMCPServer("probe", soil.DefaultVersion)
	t.Cleanup(func() { errors.PanicClose(s) })
	generative.New(
		s,
		generative.WithOpenAuthentication(
			constant.FixtureResource,
			constant.FixtureIssuer,
		),
	).Setup(guard.New(m, []string{"bravo"}).WithVerifier(v))

	return &Tester{mux: m, t: t}
}
