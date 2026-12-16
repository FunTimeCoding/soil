package gopostgres

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func describeTable(x *command_context.Context) *cobra.Command {
	var schema string
	result := &cobra.Command{
		Use:   "describe-table [table]",
		Short: "Show columns, types, and constraints for a table",
		Args:  cobra.ExactArgs(1),
		Run: func(
			command *cobra.Command,
			arguments []string,
		) {
			p := &client.DescribeTableParams{Instance: x.Instance()}

			if schema != "" {
				p.Schema = &schema
			}

			r, e := x.Client().DescribeTable(command.Context(), arguments[0], p)
			x.Terminal().EmitValue(r, e)
		},
	}
	result.Flags().StringVar(
		&schema,
		"schema",
		"",
		"Schema name (default: public)",
	)

	return result
}
