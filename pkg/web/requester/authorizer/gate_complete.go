package authorizer

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func gateComplete() bool {
	return environment.Optional(constant.AuthorizationIssuerEnvironment) != "" &&
		environment.Optional(
			constant.AuthorizationClientIdentifierEnvironment,
		) != "" &&
		environment.Optional(constant.AuthorizationClientSecretEnvironment) != ""
}
