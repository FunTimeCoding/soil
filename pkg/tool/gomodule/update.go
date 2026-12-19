package gomodule

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/go_mod"
	"github.com/funtimecoding/soil/pkg/project"
	"github.com/funtimecoding/soil/pkg/runtime"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomodule/configuration"
	"github.com/funtimecoding/soil/pkg/tool/gomodule/constant"
)

func update(
	x context.Context,
	t *terminal.Terminal,
	directory string,
	exclusives []string,
	downgrades []string,
	continueOnError bool,
	token string,
) {
	images := configuration.Load(directory).GolangImage

	if missing := project.MissingFiles(directory, images); len(missing) > 0 {
		t.Exitf(
			"golang_image in %s lists missing files: %s\n",
			constant.ConfigurationPath,
			join.Comma(missing),
		)

		return
	}

	if len(exclusives) > 0 {
		console.Format("Exclusive matches: %s\n", join.Comma(exclusives))
	}

	if len(downgrades) > 0 {
		console.Format("Downgrades: %s\n", join.Comma(downgrades))
	}

	go_mod.UpdateDirectDependencies(x, directory, exclusives, continueOnError)
	go_mod.DowngradeDependencies(x, directory, downgrades)
	go_mod.Tidy(x, directory)
	v := runtime.ExecutableVersion(x)

	if v == nil {
		t.Exitf("could not determine Go version\n")

		return
	}

	system.RunDirectory(
		x,
		directory,
		soil.Go,
		soil.Mod,
		soil.Edit,
		key_value.Equals(soil.VersionArgument, v.String()),
	)
	updateContainerFile(x, directory, v, token)
	updateGitLabFile(directory, v)
	project.RaiseGolangFiles(directory, images, v)
}
