package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
)

func Show(x context.Context) {
	o := ollama.NewEnvironment()
	defer o.Close()
	console.Format("Show: %+v\n", o.MustShow(x, constant.Llama31))
}
