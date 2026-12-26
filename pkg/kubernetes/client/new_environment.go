package client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client_configuration"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func NewEnvironment() *Client {
	path := client_configuration.Path(system.Home())
	current, e := client_configuration.CurrentContext(path)
	errors.Panic(e)
	result, f := NewContext(
		path,
		current,
		WithAutoCleanup(environment.Exists(constant.AutoCleanupEnvironment)),
	)
	errors.Panic(f)

	return result
}
