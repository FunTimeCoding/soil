package gonetbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func createVirtualAddress(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var interfaceName string
	var status string
	var domainName string
	result := &cobra.Command{
		Use:   "create-virtual-address [vm] [address]",
		Short: "Assign an IP address to a virtual machine interface",
		Args:  cobra.ExactArgs(2),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(
				c.CreateVirtualAddress(
					context.Background(),
					arguments[0],
					interfaceName,
					arguments[1],
					status,
					domainName,
				),
			)
		},
	}
	result.Flags().StringVar(
		&domainName,
		"dns-name",
		"",
		"the DNS name the address answers to",
	)
	result.Flags().StringVar(
		&interfaceName,
		"interface",
		"",
		"interface name (required)",
	)
	result.Flags().StringVar(
		&status,
		"status",
		"",
		"address status (active, dhcp, reserved)",
	)
	errors.PanicOnError(result.MarkFlagRequired("interface"))

	return result
}
