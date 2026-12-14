package client_credentials

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/authorization/trust"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func NewEnvironment(audience string) *Authorizer {
	result := New(
		environment.Required(constant.AuthorizationIssuerEnvironment),
		environment.Required(constant.AuthorizationClientIdentifierEnvironment),
		environment.Required(constant.AuthorizationClientSecretEnvironment),
		audience,
	)

	if roots := trust.Environment(); roots != nil {
		result.WithTrust(roots)
	}

	return result
}
