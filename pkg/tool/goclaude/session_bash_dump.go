package goclaude

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/spf13/cobra"
)

func sessionBashDump(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "bash-dump",
		Short: "Dump all raw Bash commands across sessions",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			r, e := c.Client().GetSessionsBashDump(o.Context())

			if e != nil {
				c.Terminal().Exitln(e)

				return
			}

			for _, command := range r.Commands {
				c.Terminal().Line(command)
			}
		},
	}
}
