package client

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func NewEnvironment() *Client {
	var contexts []string

	if s := environment.Optional(constant.ContextEnvironment); s != "" {
		contexts = split.Comma(s)
	}

	result := New(client_configuration.Path(system.Home()), contexts)
	result.autoCleanup = environment.Exists(constant.AutoCleanupEnvironment)

	return result
}
