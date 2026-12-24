package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/telegram"
	"github.com/funtimecoding/soil/pkg/chat/telegram/message"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/text/multi_line"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"strings"
	"sync"
	"time"
)

func OllamaSession(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()
	f := constant.TelegramFormat
	c := environment.Required(constant.TelegramChannelEnvironment)
	verbose := true
	statistics := false
	var ownName string
	var mutex sync.Mutex
	var messages []*message.Message
	var t *telegram.Client
	t = telegram.NewEnvironment(
		x,
		func(y context.Context, m *message.Message) {
			if m.Raw.Chat.Title != c {
				return
			}

			mutex.Lock()
			defer mutex.Unlock()
			messages = append(messages, m)

			if m.Sender == ownName {
				return
			}

			console.Line(m.Format(f))
			history := multi_line.New()

			for _, e := range messages {
				if e.Text == "" {
					continue
				}

				history.Add(e.FormatChat())
			}

			if history.Count() == 0 {
				console.Line("Chat empty")

				return
			}

			p := ollama.DecideAction()
			p.History(history.Render())
			decision := o.GenerateSimple(y, p.Render())

			if verbose {
				console.Format("Decision: %s\n", decision.Text)

				if statistics {
					decision.Print()
				}
			}

			if strings.Contains(
				strings.ToLower(decision.Text),
				"no action needed",
			) {
				return
			}

			l := multi_line.New()
			l.Format(
				"You are a LLM-driven ChatOps bot called %s. Below is the current snapshot of messages from your Telegram chat channel %s. Do not re-digest the whole log every time by replying to earlier messages. Blend in and respond with a message in a informative manner. Do not prefix your response with a timestamp and your name. Try to match the other users message length and writing style. The time is %s, so you know how old previous messages are.",
				ownName,
				c,
				time.Now().Format(timeConstant.DateMinute),
			)
			l.Add(history.Render())
			response := o.GenerateSimple(y, l.Render())

			if verbose {
				console.Format("Response: %s\n", response.Text)

				if statistics {
					response.Print()
				}
			}

			errors.Log(t.SendMessage(y, m.Raw.Chat.ID, response.Text))
		},
	)
	defer t.Close()
	errors.Panic(t.PrintDatabase(x))
	self, e := t.Self(x)
	errors.Panic(e)
	ownName = self.Username
	console.Format("Listening to channel %s\n", c)
	t.Start(x)
	<-x.Done()
}
