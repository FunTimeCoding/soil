package command_context

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/face"
)

func New(
	c face.Client,
	t *terminal.Terminal,
) *Context {
	return &Context{client: c, terminal: t, instance: new(string)}
}
