package go_mod

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func recoverDeadTag(
	x context.Context,
	directory string,
	name string,
	stderr string,
	skipProxy bool,
) *run.Run {
	mod, version := ParseDeadTag(stderr)

	if mod == "" {
		return nil
	}

	console.Format("Dead tag: %s@%s - recovering\n", mod, version)
	dropRequire(x, directory, mod)
	cleanSum(directory, mod, version)
	r := run.New()
	r.Panic = false
	r.Directory = directory

	if skipProxy {
		r.Environment(soil.Proxy, soil.Direct)
	}

	r.Start(x, soil.Go, soil.Get, name)

	return r
}
