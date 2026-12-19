package goatlas

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlas/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
	"github.com/spf13/cobra"
)

func listWorkloads(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var host string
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
			f := workload_filter.New()

			if o.Flags().Changed(constant.HostArgument) {
				f.Host(host)
			}

			if o.Flags().Changed(constant.SourceArgument) {
				f.Source(source)
			}

			if o.Flags().Changed(constant.PackageArgument) {
				f.Package(packageName)
			}

			t.EmitValue(c.ListWorkloads(o.Context(), f))
		},
	}
	result.Flags().StringVar(
		&host,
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
