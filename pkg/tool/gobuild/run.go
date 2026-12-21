package gobuild

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/build"
	buildOption "github.com/funtimecoding/soil/pkg/build/option"
	"github.com/funtimecoding/soil/pkg/console"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobuild/option"
)

func Run(x context.Context, o *option.Build) error {
	names := o.Names

	if len(names) == 0 {
		names = programs(o.Directory)
	}

	for _, n := range names {
		console.Format("Build %s\n", n)
		p := buildOption.New()
		p.Name = n
		p.BuildTags = o.Tags
		p.Native = o.Native
		p.CopyBinary = o.Install
		p.Targets = o.Targets
		p.Directory = o.Directory
		p.WorkDirectory = o.Directory
		p.Home = o.Home

		if o.Module != "" {
			p.Module = o.Module
			p.Version = o.Version

			if e := build.Module(x, p); e != nil {
				return e
			}

			continue
		}

		p.MainPath = o.Main

		if p.MainPath == "" {
			if p.MainPath = build.GuessMainPath(o.Directory, n); p.MainPath == "" {
				return fmt.Errorf(
					"no %s/%s/main.go",
					systemConstant.CommandPath,
					n,
				)
			}
		}

		p.Output = o.Output
		build.Architectures(x, p)
	}

	return nil
}
