package authorizer

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/client_credentials"
)

func Environment(
	tokenEnvironment string,
	audience string,
) face.Authorizer {
	if token := environment.Optional(tokenEnvironment); token != "" {
		return attributed(bearer.New(token))
	}

	if gateComplete() {
		return client_credentials.NewEnvironment(audience)
	}

	if a := refreshToken(audience); a != nil {
		return attributed(a)
	}

	system.Exitf(
		1,
		constant.CredentialMissingFormat,
		tokenEnvironment,
		constant.AuthorizationIssuerEnvironment,
		constant.AuthorizationClientIdentifierEnvironment,
		constant.AuthorizationClientSecretEnvironment,
	)

	return nil
}
