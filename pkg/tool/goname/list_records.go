package goname

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/hetzner"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func listRecords(
	c *hetzner.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-records [zone]",
		Short: "List records in a zone",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			z := findZone(o.Context(), c, arguments[0], t)

			for _, r := range c.Records(o.Context(), z) {
				console.Format(
					"%s %s %s\n",
					r.Type,
					r.Name,
					join.CommaSpace(r.Values),
				)
			}
		},
	}
}
