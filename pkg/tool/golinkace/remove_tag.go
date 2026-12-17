package golinkace

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/golinkace/command_context"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/client"
	"github.com/spf13/cobra"
	"strconv"
)

func removeTag(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "remove-tag <link-id> <tag-name>",
		Short: "Remove a tag from a link",
		Args:  cobra.ExactArgs(2),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			identifier, e := strconv.Atoi(arguments[0])
			errors.PanicOnError(e)
			c.Terminal().EmitValue(
				c.Client().RemoveTag(
					o.Context(),
					int32(identifier),
					client.RemoveTagJSONRequestBody{Name: arguments[1]},
				),
			)
		},
	}
}
