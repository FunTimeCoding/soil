package goatlas

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlas/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/spf13/cobra"
)

func listWorkloads(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var place string
	var source string
	var packageName string
	result := &cobra.Command{
		Use:   "list-workloads",
		Short: "List workloads, each line as last seen",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(
				c.ListWorkloads(o.Context(), place, source, packageName),
			)
		},
	}
	result.Flags().StringVar(
		&place,
		constant.HostArgument,
		"",
		constant.HostUsage,
	)
	result.Flags().StringVar(
		&source,
		constant.SourceArgument,
		"",
		constant.SourceUsage,
	)
	result.Flags().StringVar(
		&packageName,
		constant.PackageArgument,
		"",
		constant.PackageUsage,
	)

	return result
}
