package goatlas

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlas/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
	"github.com/spf13/cobra"
)

func listLeases(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var unclaimed bool
	var host string
	result := &cobra.Command{
		Use:   "list-leases",
		Short: "List DHCP leases seen on the network and the hosts they resolve to",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			f := lease_filter.New()

			if o.Flags().Changed(constant.HostArgument) {
				f.Host(host)
			}

			if unclaimed {
				f.Unclaimed()
			}

			t.EmitValue(c.ListLeases(o.Context(), f))
		},
	}
	result.Flags().BoolVar(
		&unclaimed,
		constant.UnclaimedArgument,
		false,
		constant.UnclaimedUsage,
	)
	result.Flags().StringVar(
		&host,
		constant.HostArgument,
		"",
		constant.HostUsage,
	)

	return result
}
