package gobuild

import (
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
	directory string,
	home string,
) {
	for _, b := range installed.Outdated(
		system.FindDirectoryUp(directory, gitConstant.Directory),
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
		o.CopyToBin = true
		o.OperatingSystem = runtime.GOOS
		o.Architecture = runtime.GOARCH
		build.Go(o)
	}
}
