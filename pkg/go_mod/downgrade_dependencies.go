package go_mod

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func DowngradeDependencies(
	x context.Context,
	directory string,
	v []string,
) {
	for _, e := range v {
		console.Format("Downgrade: %s\n", e)
		system.RunDirectory(x, directory, soil.Go, soil.Get, e)
	}

	if len(v) > 0 {
		Tidy(x, directory)
	}
}
