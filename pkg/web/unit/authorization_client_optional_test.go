package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"os"
	"testing"
)

func TestOptionalSignOnIsOffForCallingClient(t *testing.T) {
	t.Setenv(constant.AuthorizationIssuerEnvironment, "https://issuer.example")
	t.Setenv(constant.AuthorizationClientIdentifierEnvironment, "alfa")
	t.Setenv(constant.AuthorizationClientSecretEnvironment, "bravo")
	t.Setenv(constant.AuthorizationEncryptionSecretEnvironment, "")
	assert.FatalOnError(
		t,
		os.Unsetenv(constant.AuthorizationEncryptionSecretEnvironment),
	)
	assert.True(t, client.OptionalEnvironment() == nil)
}

func TestOptionalSignOnIsOnWithCookieKey(t *testing.T) {
	t.Setenv(constant.AuthorizationEncryptionSecretEnvironment, "charlie")
	assert.True(t, client.OptionalEnvironment() != nil)
}
