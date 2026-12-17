package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/openai/site"
)

func Extract(x context.Context) {
	s := site.New(x)
	defer s.Close()
	s.ExtractFlow(x, true)
}
