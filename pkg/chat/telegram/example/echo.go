package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/telegram"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
)

func Echo(x context.Context) {
	f := constant.TelegramFormat
	var c *telegram.Client
	c = telegram.NewEnvironment(
		x,
		func(y context.Context, m *message.Message) {
			console.Line(m.Format(f))
			errors.Log(c.Reply(y, m, m.Text))
		},
	)
	defer c.Close()
	c.Start(x)
	<-x.Done()
}
