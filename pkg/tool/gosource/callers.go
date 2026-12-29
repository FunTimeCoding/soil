package gosource

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosource/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/face"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"github.com/spf13/cobra"
)

func callers(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var module string
	result := &cobra.Command{
		Use:   "callers <package> <type>",
		Short: "Report who calls each method a type declares - a struct, an interface or a library's type - by kind and calling function, as JSON",
		Args:  cobra.ExactArgs(2),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			p := &client.GetCallersParams{
				Package: arguments[0],
				Type:    arguments[1],
			}

			if module != "" {
				p.Module = &module
			}

			t.EmitValue(c.GetCallers(o.Context(), p))
		},
	}
	result.Flags().StringVar(
		&module,
		constant.ModuleFlag,
		"",
		"count only this module's calls, by its name in the gosourced inventory; every module when absent",
	)

	return result
}
