package goclaude

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/claude_launch"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/spf13/cobra"
	"os"
	"syscall"
)

func claude(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:                "claude [claude arguments]",
		Short:              "Start Claude Code with its callsign reserved, the channel and bash",
		DisableFlagParsing: true,
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			terminal := system.IsTerminal()
			l, e := claude_launch.New(
				arguments,
				os.Environ(),
				terminal,
				func(resumed string) string {
					return RunReserve(o.Context(), c.Client(), resumed)
				},
			)

			if e != nil {
				c.Terminal().Exitln(e.Error())
			}

			if terminal && l.Profile != "" {
				writer.Print(os.Stdout, constant.ITermProfileFormat, l.Profile)
			}

			errors.PanicOnError(
				syscall.Exec(
					l.Program,
					append([]string{constant.ClaudeProgram}, l.Arguments...),
					l.Environment,
				),
			)
		},
	}
}
