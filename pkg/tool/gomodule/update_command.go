package gomodule

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	githubConstant "github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomodule/constant"
	"github.com/spf13/cobra"
)

func updateCommand(
	directory string,
	t *terminal.Terminal,
) *cobra.Command {
	var tolerateError bool
	var exclusives []string
	var downgrades []string
	result := &cobra.Command{
		Use:   constant.UpdateUsage,
		Short: "Update direct dependencies, tidy, and sync the Go version into build files",
		Args:  cobra.NoArgs,
		Run: func(
			c *cobra.Command,
			_ []string,
		) {
			update(
				c.Context(),
				t,
				directory,
				exclusives,
				downgrades,
				tolerateError,
				t.Required(githubConstant.TokenEnvironment),
			)
		},
	}
	f := result.Flags()
	f.BoolVar(
		&tolerateError,
		argumentConstant.Continue,
		false,
		"Keep going after an error",
	)
	f.StringSliceVar(
		&exclusives,
		argumentConstant.Exclusive,
		nil,
		"One or more matches to exclusively update, comma separated",
	)
	f.StringSliceVar(
		&downgrades,
		argumentConstant.Downgrade,
		nil,
		"One or more downgrades to apply after update, comma separated",
	)

	return result
}
