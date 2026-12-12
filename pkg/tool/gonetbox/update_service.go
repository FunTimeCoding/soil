package gonetbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/spf13/cobra"
	"strconv"
)

func updateService(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var name string
	var protocol string
	var ports []int32
	var addresses []string
	var description string
	var override string
	result := &cobra.Command{
		Use:   "update-service [identifier]",
		Short: "Change a service; a repeated flag replaces its whole list, an empty value clears",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			identifier, e := strconv.Atoi(arguments[0])
			errors.PanicOnError(e)
			given := o.Flags().Changed
			body := client.UpdateServiceRequest{}

			if given("name") {
				body.Name = &name
			}

			if given("protocol") {
				body.Protocol = &protocol
			}

			if given("port") {
				body.Ports = &ports
			}

			if given("address") {
				body.Addresses = &addresses
			}

			if given("description") {
				body.Description = &description
			}

			if given("dns-name-override") {
				body.DomainNameOverride = &override
			}

			t.EmitValue(
				c.UpdateService(context.Background(), int64(identifier), body),
			)
		},
	}
	result.Flags().StringVar(&name, "name", "", "new name")
	result.Flags().StringVar(&protocol, "protocol", "", "tcp, udp or sctp")
	result.Flags().Int32SliceVar(
		&ports,
		"port",
		nil,
		"port it listens on, repeated for several",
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
		"the name clients reach it by; empty clears it",
	)

	return result
}
