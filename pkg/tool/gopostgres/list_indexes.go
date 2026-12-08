package gopostgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func listIndexes(x *command_context.Context) *cobra.Command {
	var schema string
	var table string
	result := &cobra.Command{
		Use:   "list-indexes",
		Short: "List indexes on a table",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			p := &client.ListIndexesParams{
				Instance: x.Instance(),
				Table:    table,
			}

			if schema != "" {
				p.Schema = &schema
			}

			r, e := x.Client().ListIndexes(context.Background(), p)
			x.Terminal().EmitValue(r, e)
		},
	}
	result.Flags().StringVar(&table, "table", "", "Table name (required)")
	result.Flags().StringVar(
		&schema,
		"schema",
		"",
		"Schema name (default: public)",
	)
	errors.PanicOnError(result.MarkFlagRequired("table"))

	return result
}
