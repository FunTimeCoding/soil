package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram"
	"github.com/funtimecoding/soil/pkg/console"
)

func User(x context.Context) {
	c := telegram.NewEnvironment(x)
	defer c.Close()
	console.Format("User: %s\n", c.Self().UserName)
}
