package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/generative/openai/site"
)

func Open() {
	a := argument.NewSimple("brave-open")
	a.ParseSimple()
	x := context.Background()
	s := site.New(x)
	defer s.Close()
	s.OpenChat(x, a.RequiredPositional(0, "CHAT"))
}
