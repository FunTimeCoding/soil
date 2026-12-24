package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/telegram"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/funtimecoding/soil/pkg/console"
)

func Update(x context.Context) {
	f := constant.TelegramFormat
	c := telegram.NewEnvironment(
		x,
		func(_ context.Context, m *message.Message) {
			console.Line(m.Format(f))
		},
	)
	defer c.Close()
	c.Start(x)
	<-x.Done()
}
