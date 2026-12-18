package goatlas

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlas/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/spf13/cobra"
)

func listLeases(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var unclaimed bool
	var place string
	result := &cobra.Command{
		Use:   "list-leases",
		Short: "List DHCP leases seen on the network and the hosts they resolve to",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListLeases(o.Context(), place, unclaimed))
		},
	}
	result.Flags().BoolVar(
		&unclaimed,
		constant.UnclaimedArgument,
		false,
		constant.UnclaimedUsage,
	)
	result.Flags().StringVar(
		&place,
		constant.HostArgument,
		"",
		constant.HostUsage,
	)

	return result
}
