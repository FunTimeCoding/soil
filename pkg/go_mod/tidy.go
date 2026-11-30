package go_mod

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func Tidy(directory string) {
	system.RunDirectory(directory, soil.Go, soil.Mod, soil.Tidy)
}
