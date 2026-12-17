package golinkace

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/golinkace/command_context"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/client"
	"github.com/spf13/cobra"
	"strconv"
)

func appendList(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "append-list <link-id> <list-name>",
		Short: "Add a list to a link",
		Args:  cobra.ExactArgs(2),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			identifier, e := strconv.Atoi(arguments[0])
			errors.PanicOnError(e)
			c.Terminal().EmitValue(
				c.Client().AppendList(
					o.Context(),
					int32(identifier),
					client.AppendListJSONRequestBody{Name: arguments[1]},
				),
			)
		},
	}
}
