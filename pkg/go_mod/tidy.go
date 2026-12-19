package go_mod

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func Tidy(x context.Context, directory string) {
	system.RunDirectory(x, directory, soil.Go, soil.Mod, soil.Tidy)
}
