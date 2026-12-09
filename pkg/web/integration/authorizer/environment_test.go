package authorizer

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/integration/keychain_tester"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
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

		t.Setenv(constant.AuthorizationIssuerEnvironment, "https://gate.test")
		authorizer.Environment("ALFA_TOKEN", "bravo")

		return
	}

	keychain_tester.New(t, "44")
	r := run.New().NoPanic()
	r.Environment(constant.CredentialFixtureChildEnvironment, "1")
	r.Start(os.Args[0], "-test.run=^TestEnvironmentWithNoCredentialNamesToken$")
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
