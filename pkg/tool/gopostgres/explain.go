package gopostgres

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func explain(x *command_context.Context) *cobra.Command {
	var analyze bool
	result := &cobra.Command{
		Use:   "explain [sql]",
		Short: "Show execution plan for a SQL query",
		Args:  cobra.ExactArgs(1),
		Run: func(
			command *cobra.Command,
			arguments []string,
		) {
			r, e := x.Client().Explain(
				command.Context(),
				client.ExplainJSONRequestBody{
					Instance: x.Instance(),
					Sql:      arguments[0],
					Analyze:  &analyze,
				},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
	result.Flags().BoolVar(&analyze, "analyze", false, "Run EXPLAIN ANALYZE")

	return result
}
