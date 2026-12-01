package digest_server

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(
	t *testing.T,
	user string,
	password string,
) *Server {
	t.Helper()
	result := &Server{
		user:     user,
		password: password,
		nonce:    constant.DigestFixtureFirstNonce,
	}
	result.Server = httptest.NewServer(http.HandlerFunc(result.serve))
	t.Cleanup(result.Close)

	return result
}
