package gopostgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func tableSizes(x *command_context.Context) *cobra.Command {
	var schema string
	result := &cobra.Command{
		Use:   "table-sizes",
		Short: "Show row counts and disk usage for tables",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			p := &client.TableSizesParams{Instance: x.Instance()}

			if schema != "" {
				p.Schema = &schema
			}

			r, e := x.Client().TableSizes(context.Background(), p)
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
