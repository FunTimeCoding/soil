package gobuild

import (
	"context"
	"github.com/funtimecoding/soil/pkg/build"
	"github.com/funtimecoding/soil/pkg/build/option"
	"github.com/funtimecoding/soil/pkg/console"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/lint/installed"
	"github.com/funtimecoding/soil/pkg/system"
	"log"
	"runtime"
)

func rebuildStale(
	x context.Context,
	directory string,
	home string,
) {
	for _, b := range installed.Outdated(
		x,
		system.MarkerDirectory(directory, gitConstant.Directory),
	) {
		console.Format("Rebuild %s in %s\n", b.Name, b.Directory)
		mainPath := build.GuessMainPath(b.Directory, b.Name)

		if mainPath == "" {
			log.Panicf("could not find main.go for %s", b.Name)
		}

		o := option.New()
		o.Name = b.Name
		o.MainPath = mainPath
		o.Directory = b.Directory
		o.WorkDirectory = b.Directory
		o.Home = home
		o.CopyBinary = true
		o.OperatingSystem = runtime.GOOS
		o.Architecture = runtime.GOARCH
		build.Go(x, o)
	}
}
