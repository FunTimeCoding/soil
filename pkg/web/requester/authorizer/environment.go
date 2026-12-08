package authorizer

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/client_credentials"
)

func Environment(
	tokenEnvironment string,
	audience string,
) face.Authorizer {
	if token := environment.Optional(tokenEnvironment); token != "" {
		return bearer.New(token)
	}

	return client_credentials.NewEnvironment(audience)
}
