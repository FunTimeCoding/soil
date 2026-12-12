package gonetbox

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/reshape"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/reshape/option"
	"github.com/spf13/cobra"
)

func schema(t *terminal.Terminal) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   "schema",
		Short: "Fix and trim the NetBox OpenAPI schema for client generation",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			if e := reshape.Run(o); e != nil {
				t.Exitln(e)
			}
		},
	}
	result.Flags().StringVar(
		&o.Source,
		argumentConstant.Source,
		"",
		"NetBox OpenAPI schema to read",
	)
	result.Flags().StringVar(
		&o.Output,
		argumentConstant.Output,
		"",
		"where the fixed, trimmed schema goes",
	)

	return result
}
