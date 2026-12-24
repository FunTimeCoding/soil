package goclaude

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/unsigned_integers"
	"github.com/spf13/cobra"
)

func messageRead(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "read <identifier>...",
		Short: "Read coordination messages whole by number",
		Args:  cobra.MinimumNArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			var identifiers []int

			for _, a := range arguments {
				identifiers = append(
					identifiers,
					int(unsigned_integers.MustParse(a)),
				)
			}

			text, e := ReadMessages(o.Context(), c.Client(), identifiers)

			if e != nil {
				c.Terminal().Exitln(e)

				return
			}

			c.Terminal().Line(text)
		},
	}
}
