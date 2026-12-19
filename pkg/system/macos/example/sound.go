package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	soundConstant "github.com/funtimecoding/soil/pkg/sound/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func Sound(x context.Context) {
	console.Line(system.Run(x, soundConstant.Afplay, soundConstant.SosumiPath))
	console.Line(system.Run(x, soundConstant.Afplay, soundConstant.TinkPath))
}
