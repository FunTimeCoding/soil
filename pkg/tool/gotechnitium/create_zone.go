package gotechnitium

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/technitium"
	"github.com/spf13/cobra"
)

func createZone(c *technitium.Client) *cobra.Command {
	var zoneType string
	result := &cobra.Command{
		Use:   "create-zone [name]",
		Short: "Create a new authoritative zone",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			domain := c.MustCreateZone(o.Context(), arguments[0], zoneType)
			console.Format("created zone: %s\n", domain)
		},
	}
	result.Flags().StringVar(
		&zoneType,
		"type",
		"Primary",
		"zone type (Primary, Secondary, Stub, Forwarder)",
	)

	return result
}
