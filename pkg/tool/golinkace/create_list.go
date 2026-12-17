package golinkace

import (
	"github.com/funtimecoding/soil/pkg/tool/golinkace/command_context"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/client"
	"github.com/spf13/cobra"
)

func createList(c *command_context.Context) *cobra.Command {
	var description string
	result := &cobra.Command{
		Use:   "create-list <name>",
		Short: "Create a new list",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			c.Terminal().EmitValue(
				c.Client().CreateList(
					o.Context(),
					client.CreateListJSONRequestBody{
						Name:        arguments[0],
						Description: &description,
					},
				),
			)
		},
	}
	result.Flags().StringVar(
		&description,
		"description",
		"",
		"list description",
	)

	return result
}
