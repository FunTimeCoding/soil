package command_context

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/face"
)

type Context struct {
	client   face.Client
	terminal *terminal.Terminal
	instance *string
}
