package authorizer

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer"
	"os"
	"testing"
)

func TestEnvironmentWithNeitherCredentialNamesToken(t *testing.T) {
	if os.Getenv(constant.CredentialFixtureChildEnvironment) != "" {
		for _, name := range []string{
			"ALFA_TOKEN",
			constant.AuthorizationIssuerEnvironment,
			constant.AuthorizationClientIdentifierEnvironment,
			constant.AuthorizationClientSecretEnvironment,
		} {
			assert.FatalOnError(t, os.Unsetenv(name))
		}

		authorizer.Environment("ALFA_TOKEN", "bravo")

		return
	}

	r := run.New().NoPanic()
	r.Environment(constant.CredentialFixtureChildEnvironment, "1")
	r.Start(
		os.Args[0],
		"-test.run=^TestEnvironmentWithNeitherCredentialNamesToken$",
	)
	assert.Integer(t, 1, r.Exit)
	assert.String(
		t,
		join.Empty(
			"ALFA_TOKEN not set, nor AUTHORIZATION_ISSUER,",
			" AUTHORIZATION_CLIENT_IDENTIFIER and AUTHORIZATION_CLIENT_SECRET",
			" for gate",
		),
		r.ErrorString,
	)
}
