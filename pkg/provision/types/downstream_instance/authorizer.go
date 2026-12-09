package downstream_instance

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/client_credentials"
)

func (i *Instance) Authorizer() face.Authorizer {
	if i.Token != "" {
		return bearer.New(i.Token)
	}

	return client_credentials.NewEnvironment(i.Name)
}
