package gomodule

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/go_mod/check/version"
	"github.com/funtimecoding/soil/pkg/go_mod/check/version/option"
	"github.com/funtimecoding/soil/pkg/runtime"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomodule/constant"
	"github.com/spf13/cobra"
)

func versionCommand(
	directory string,
	o *option.Version,
	t *terminal.Terminal,
) *cobra.Command {
	var skip string
	result := &cobra.Command{
		Use:   constant.VersionUsage,
		Short: "Check the Go version of every project below a path",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			c *cobra.Command,
			arguments []string,
		) {
			if len(arguments) > 0 {
				o.Path = argumentPath(directory, arguments)
			}

			if len(o.Skip) == 0 && skip != "" {
				o.Skip = split.Comma(skip)
			}

			v := runtime.ExecutableVersion(c.Context())

			if v == nil {
				t.Exitf("could not get Go version\n")

				return
			}

			o.RuntimeVersion = v.String()
			version.Check(o)
		},
	}
	f := result.Flags()
	f.BoolVar(&o.Notation, argumentConstant.Notation, false, "JSON output")
	f.BoolVar(&o.All, argumentConstant.All, false, "Include filtered in output")
	f.StringVar(&skip, argumentConstant.Skip, "", "Skip matches")
	f.IntVar(
		&o.Depth,
		argumentConstant.Depth,
		constant.DefaultDepth,
		"Depth to scan for Go projects",
	)

	return result
}
