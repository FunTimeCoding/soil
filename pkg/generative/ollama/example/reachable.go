package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
)

func Reachable(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()
	errors.Panic(o.Reachable(x))
}
