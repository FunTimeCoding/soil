package client_credentials

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func NewEnvironment(audience string) *Authorizer {
	return New(
		environment.Required(constant.AuthorizationIssuerEnvironment),
		environment.Required(constant.AuthorizationClientIdentifierEnvironment),
		environment.Required(constant.AuthorizationClientSecretEnvironment),
		audience,
	)
}
