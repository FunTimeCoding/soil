package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/generative/openai/site"
)

func Send() {
	a := argument.NewSimple("brave-send")
	a.ParseSimple()
	x := context.Background()
	s := site.New(x)
	defer s.Close()
	s.Send(x, a.RequiredPositional(0, "TEXT"))
}
