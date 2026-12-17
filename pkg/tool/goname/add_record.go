package goname

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/hetzner"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func addRecord(
	c *hetzner.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "add-record [zone] [name] [type] [value]",
		Short: "Add a record - CNAME targets need the trailing dot",
		Args:  cobra.ExactArgs(4),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			z := findZone(o.Context(), c, arguments[0], t)
			c.CreateRecord(
				o.Context(),
				z,
				arguments[1],
				arguments[2],
				arguments[3],
			)
			console.Format(
				"added %s %s.%s -> %s\n",
				arguments[2],
				arguments[1],
				arguments[0],
				arguments[3],
			)
		},
	}
}
