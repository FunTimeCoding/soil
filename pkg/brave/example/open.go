package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/generative/openai/site"
)

func Open(x context.Context) {
	a := argument.NewSimple("brave-open")
	a.ParseSimple()
	s := site.New(x)
	defer s.Close()
	s.OpenChat(x, a.RequiredPositional(0, "CHAT"))
}
