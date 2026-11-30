package gomodule

import (
	"github.com/funtimecoding/soil/pkg/console"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/go_mod"
	"github.com/funtimecoding/soil/pkg/runtime"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
)

func update(
	t *terminal.Terminal,
	directory string,
	exclusives []string,
	downgrades []string,
	continueOnError bool,
	token string,
) {
	if len(exclusives) > 0 {
		console.Format("Exclusive matches: %s\n", join.Comma(exclusives))
	}

	if len(downgrades) > 0 {
		console.Format("Downgrades: %s\n", join.Comma(downgrades))
	}

	go_mod.UpdateDirectDependencies(directory, exclusives, continueOnError)
	go_mod.DowngradeDependencies(directory, downgrades)
	go_mod.Tidy(directory)
	v := runtime.ExecutableVersion()

	if v == nil {
		t.Exitf("could not determine Go version\n")

		return
	}

	system.RunDirectory(
		directory,
		soil.Go,
		soil.Mod,
		soil.Edit,
		key_value.Equals(soil.VersionArgument, v.String()),
	)
	updateContainerFile(directory, v, token)
	updateGitLabFile(directory, v.String())
}
