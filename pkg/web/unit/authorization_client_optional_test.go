package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"os"
	"testing"
)

func TestOptionalSignOnIsOffWithIssuerAlone(t *testing.T) {
	t.Setenv(constant.AuthorizationIssuerEnvironment, "https://issuer.example")
	t.Setenv(constant.AuthorizationClientIdentifierEnvironment, "")
	assert.FatalOnError(
		t,
		os.Unsetenv(constant.AuthorizationClientIdentifierEnvironment),
	)
	assert.True(t, client.OptionalEnvironment() == nil)
}

func TestOptionalSignOnIsOnWithClient(t *testing.T) {
	t.Setenv(constant.AuthorizationIssuerEnvironment, "https://issuer.example")
	t.Setenv(constant.AuthorizationClientIdentifierEnvironment, "alfa")
	assert.True(t, client.OptionalEnvironment() != nil)
}
