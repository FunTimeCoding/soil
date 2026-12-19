package goc

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/ceph/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/system/join"
	"slices"
)

func Run(
	x context.Context,
	base string,
	selected string,
	verbose bool,
) {
	file := environment.Required(constant.ConfigurationEnvironment)

	if verbose {
		console.Format("File: %s\n", file)
		console.Format("Base: %s\n", base)
	}

	active := split.Slash(file)[5]

	if verbose {
		console.Format("Active: %s\n", active)
	}

	directories := system.Directories(base)

	if selected == "" {
		for _, d := range directories {
			if d == active {
				console.Format("* %s\n", d)
			} else {
				console.Format("  %s\n", d)
			}
		}

		return
	}

	if !slices.Contains(directories, selected) {
		console.Format("Unexpected: %s\n", selected)

		return
	}

	name := configurationName(base, selected)
	newConfiguration := join.Absolute(
		base,
		selected,
		constant.ClientConfiguration,
	)
	newArgument := fmt.Sprintf(
		"-n %s --keyring=%s",
		fmt.Sprintf("client.%s", name),
		join.Absolute(
			base,
			selected,
			fmt.Sprintf("constant.client.%s.keyring", name),
		),
	)

	if verbose {
		console.Format("newConfiguration: %s\n", newConfiguration)
		console.Format("newArgument: %s\n", newArgument)
	}

	environment.SetTerminal(
		x,
		constant.ConfigurationEnvironment,
		newConfiguration,
	)
	environment.SetTerminal(x, constant.ArgumentEnvironment, newArgument)
}
