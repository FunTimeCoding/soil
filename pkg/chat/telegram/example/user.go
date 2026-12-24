package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
)

func User(x context.Context) {
	c := telegram.NewEnvironment(x, nil)
	defer c.Close()
	self, e := c.Self(x)
	errors.Panic(e)
	console.Format("User: %s\n", self.Username)
}
