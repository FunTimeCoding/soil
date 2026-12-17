package goname

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/hetzner"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func deleteRecord(
	c *hetzner.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "delete-record [zone] [name] [type]",
		Short: "Delete a record",
		Args:  cobra.ExactArgs(3),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			z := findZone(o.Context(), c, arguments[0], t)
			c.DeleteRecord(o.Context(), z, arguments[1], arguments[2])
			console.Format(
				"deleted %s %s.%s\n",
				arguments[2],
				arguments[1],
				arguments[0],
			)
		},
	}
}
