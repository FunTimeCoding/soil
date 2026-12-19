package authorizer

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/integration/keychain_tester"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestEnvironmentWithNoCredentialNamesToken(t *testing.T) {
	if os.Getenv(constant.CredentialFixtureChildEnvironment) != "" {
		for _, name := range []string{
			"ALFA_TOKEN",
			constant.AuthorizationClientIdentifierEnvironment,
			constant.AuthorizationClientSecretEnvironment,
		} {
			assert.FatalOnError(t, os.Unsetenv(name))
		}

		assert.FatalOnError(
			t,
			os.Unsetenv(constant.AuthorizationIssuerEnvironment),
		)
		authorizer.Environment("ALFA_TOKEN", "bravo")

		return
	}

	r := run.New().NoPanic()
	r.Environment(constant.CredentialFixtureChildEnvironment, "1")
	r.Start(
		t.Context(),
		os.Args[0],
		"-test.run=^TestEnvironmentWithNoCredentialNamesToken$",
	)
	assert.Integer(t, 1, r.Exit)
	assert.String(
		t,
		join.Empty(
			"ALFA_TOKEN not set, nor AUTHORIZATION_ISSUER,",
			" AUTHORIZATION_CLIENT_IDENTIFIER and AUTHORIZATION_CLIENT_SECRET",
			" for gate, nor a sign-in: run gogate login",
		),
		r.ErrorString,
	)
}

func TestEnvironmentTakesKeptSignInAfterToken(t *testing.T) {
	keychain_tester.New(t, "")
	t.Setenv(constant.AuthorizationIssuerEnvironment, "https://gate.test")

	for _, name := range []string{
		"ALFA_TOKEN",
		constant.AuthorizationClientIdentifierEnvironment,
		constant.AuthorizationClientSecretEnvironment,
		constant.ClaudeSessionEnvironment,
	} {
		t.Setenv(name, "")
		assert.FatalOnError(t, os.Unsetenv(name))
	}

	signed, okay := authorizer.Environment("ALFA_TOKEN", "bravo").(*refresh_token.Authorizer)
	assert.True(t, okay)
	signed.Close()
	t.Setenv("ALFA_TOKEN", "charlie")
	_, okay = authorizer.Environment("ALFA_TOKEN", "bravo").(*bearer.Bearer)
	assert.True(t, okay)
}

func TestSignedOutClientSaysSoBeforeAnyNetworkCall(t *testing.T) {
	keychain_tester.New(t, "44")
	t.Setenv(soil.HomeEnvironment, t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv(constant.AuthorizationIssuerEnvironment, "http://127.0.0.1:9")

	for _, name := range []string{
		"ALFA_TOKEN",
		constant.AuthorizationClientIdentifierEnvironment,
		constant.AuthorizationClientSecretEnvironment,
		constant.ClaudeSessionEnvironment,
	} {
		t.Setenv(name, "")
		assert.FatalOnError(t, os.Unsetenv(name))
	}

	a, okay := authorizer.Environment("ALFA_TOKEN", "bravo").(*refresh_token.Authorizer)
	assert.True(t, okay)
	t.Cleanup(a.Close)
	e := a.Authorize(
		httptest.NewRequest(http.MethodGet, "http://alfa.test/", nil),
	)
	assert.String(
		t,
		"not signed in at http://127.0.0.1:9: run gogate login",
		e.Error(),
	)
}
