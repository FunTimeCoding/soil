package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/generative/ollama/chat_request"
)

func Chat(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()
	r := chat_request.New()
	f := consoleConstant.ColorFormat
	r.System(
		"You are a ChatOps bot. Respond in the users message length and writing style.",
	)
	r.User("My server is down.")
	console.Line("Messages 1:")
	r.Print()
	console.Line()
	a1 := o.MustChat(x, r)
	console.Format("Response 1: %+v\n", a1.Format(f))
	console.Line()
	r.Message(a1.Message)
	r.User("What else can you suggest?")
	console.Line("Messages 2:")
	r.Print()
	console.Line()
	a2 := o.MustChat(x, r)
	console.Format("Response 2: %+v\n", a2.Format(f))
}
