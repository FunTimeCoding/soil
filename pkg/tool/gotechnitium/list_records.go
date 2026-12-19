package gotechnitium

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/technitium"
	"github.com/spf13/cobra"
)

func listRecords(c *technitium.Client) *cobra.Command {
	var all bool
	result := &cobra.Command{
		Use:   "list-records [domain]",
		Short: "List records for a zone or domain",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			for _, r := range c.MustRecords(o.Context(), arguments[0], all) {
				console.Format("%s %s %v\n", r.Name, r.Type, r.Payload)
			}
		},
	}
	result.Flags().BoolVar(&all, "all", false, "list all records in the zone")

	return result
}
