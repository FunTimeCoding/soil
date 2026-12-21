package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/telegram"
	"github.com/funtimecoding/soil/pkg/console"
)

func Echo(x context.Context) {
	c := telegram.NewEnvironment(x)
	defer c.Close()
	f := constant.TelegramFormat

	for _, m := range c.Messages() {
		console.Line(m.Format(f))
		c.Reply(m.Update, m.Text)
	}
}
