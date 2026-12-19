package gohook

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gohook/configuration"
	"github.com/funtimecoding/soil/pkg/tool/gohook/constant"
	"github.com/funtimecoding/soil/pkg/tool/gohook/option"
	"github.com/spf13/cobra"
)

func runCommand(
	root string,
	input func() string,
	t *terminal.Terminal,
) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.RunUsage,
		Short: "Run the jobs of one hook whose paths changed",
		Args:  cobra.MinimumNArgs(1),
		Run: func(
			m *cobra.Command,
			arguments []string,
		) {
			o.Hook = arguments[0]
			o.Arguments = arguments[1:]
			o.Input = input()

			if c := Run(m.Context(), configuration.Load(root), o); c != 0 {
				t.Exit(c)
			}
		},
	}
	result.Flags().StringVar(
		&o.Base,
		argumentConstant.Base,
		"",
		"Base commit; defaults to the range the hook implies",
	)
	result.Flags().StringVar(
		&o.Head,
		argumentConstant.Head,
		gitConstant.HeadReference,
		"Head commit",
	)
	result.Flags().BoolVar(
		&o.Verbose,
		argumentConstant.Verbose,
		false,
		"Print the range, skipped jobs and executed jobs",
	)

	return result
}
