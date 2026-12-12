package gonetbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/spf13/cobra"
)

func createService(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var device string
	var machine string
	var protocol string
	var ports []int32
	var addresses []string
	var description string
	var override string
	result := &cobra.Command{
		Use:   "create-service [name]",
		Short: "Record a service on a device or virtual machine",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			body := client.CreateServiceRequest{
				Name:     arguments[0],
				Protocol: protocol,
				Ports:    ports,
			}

			if device != "" {
				body.Device = &device
			}

			if machine != "" {
				body.VirtualMachine = &machine
			}

			if len(addresses) > 0 {
				body.Addresses = &addresses
			}

			if description != "" {
				body.Description = &description
			}

			if override != "" {
				body.DomainNameOverride = &override
			}

			t.EmitValue(c.CreateService(context.Background(), body))
		},
	}
	result.Flags().StringVar(&device, "device", "", "device it runs on")
	result.Flags().StringVar(
		&machine,
		"virtual-machine",
		"",
		"virtual machine it runs on",
	)
	result.Flags().StringVar(
		&protocol,
		"protocol",
		"",
		"tcp, udp or sctp (required)",
	)
	result.Flags().Int32SliceVar(
		&ports,
		"port",
		nil,
		"port it listens on, repeated for several (required)",
	)
	result.Flags().StringArrayVar(
		&addresses,
		"address",
		nil,
		"address it listens on, one its parent holds, repeated for several",
	)
	result.Flags().StringVar(&description, "description", "", "description")
	result.Flags().StringVar(
		&override,
		"dns-name-override",
		"",
		"the name clients reach it by, where that differs from its addresses' DNS name",
	)
	errors.PanicOnError(result.MarkFlagRequired("protocol"))
	errors.PanicOnError(result.MarkFlagRequired("port"))

	return result
}
