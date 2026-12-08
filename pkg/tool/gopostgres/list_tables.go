package gopostgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func listTables(x *command_context.Context) *cobra.Command {
	var schema string
	result := &cobra.Command{
		Use:   "list-tables",
		Short: "List tables in a schema",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			p := &client.ListTablesParams{Instance: x.Instance()}

			if schema != "" {
				p.Schema = &schema
			}

			r, e := x.Client().ListTables(context.Background(), p)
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
