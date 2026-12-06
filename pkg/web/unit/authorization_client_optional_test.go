package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"os"
	"testing"
)

func TestOptionalSignOnIsOffWithoutIssuer(t *testing.T) {
	t.Setenv(constant.AuthorizationIssuerEnvironment, "")
	assert.FatalOnError(t, os.Unsetenv(constant.AuthorizationIssuerEnvironment))
	assert.True(t, client.OptionalEnvironment() == nil)
}

func TestOptionalSignOnIsOnWithIssuer(t *testing.T) {
	t.Setenv(constant.AuthorizationIssuerEnvironment, "https://issuer.example")
	assert.True(t, client.OptionalEnvironment() != nil)
}
