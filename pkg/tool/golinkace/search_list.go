package golinkace

import (
	"github.com/funtimecoding/soil/pkg/tool/golinkace/command_context"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/client"
	"github.com/spf13/cobra"
)

func searchList(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "search-list <query>",
		Short: "Search lists by name",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			entityType := "list"
			c.Terminal().EmitValue(
				c.Client().Search(
					o.Context(),
					&client.SearchParams{
						Query: arguments[0],
						Type:  &entityType,
					},
				),
			)
		},
	}
}
