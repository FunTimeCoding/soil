package github

import (
	"github.com/funtimecoding/soil/pkg/forge"
	"github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func NewEnvironment() *Client {
	result := New(environment.Required(constant.TokenEnvironment))
	result.autoCleanup = forge.AutoCleanup()

	return result
}
