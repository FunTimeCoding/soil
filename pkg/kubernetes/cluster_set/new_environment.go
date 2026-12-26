package cluster_set

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func NewEnvironment() *Set {
	var contexts []string

	if s := environment.Optional(constant.ContextEnvironment); s != "" {
		contexts = split.Comma(s)
	}

	return New(
		client_configuration.Path(system.Home()),
		contexts,
		client.WithAutoCleanup(
			environment.Exists(constant.AutoCleanupEnvironment),
		),
	)
}
