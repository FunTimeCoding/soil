package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/telegram"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/text/multi_line"
)

func OllamaReply(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()
	t := telegram.NewEnvironment(x)
	defer t.Close()
	f := constant.TelegramFormat
	c := environment.Required(constant.TelegramChannelEnvironment)
	l := multi_line.New()
	l.Format(
		"You are a helpful assistant called %s. Below is a set of lines from a chat channel. Respond with a message in a friendly and informative manner. I will worry about the formatting, time and your name. Try to blend in with the message length and writing style. You can also choose to say nothing if you feel it is not appropriate.",
		t.Self().UserName,
	)

	for _, m := range t.ChannelMessages(c) {
		if false {
			console.Line(m.Format(f))
		}

		if m.Text == "" {
			continue
		}

		l.Add(m.FormatChat())
	}

	if l.Count() > 1 {
		g := o.GenerateFast(x, l.Render())

		if false {
			console.Line(g.Text)
			g.Print()
		}

		t.SendMessage(t.Channel(c).Identifier, g.Text)
	} else {
		console.Line("Chat empty")
	}
}
