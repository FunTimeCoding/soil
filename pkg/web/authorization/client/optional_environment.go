package client

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func OptionalEnvironment() func() *Client {
	if !environment.Exists(constant.AuthorizationEncryptionSecretEnvironment) {
		return nil
	}

	return NewEnvironment
}
