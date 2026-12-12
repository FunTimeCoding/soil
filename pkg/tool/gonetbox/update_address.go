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

func updateAddress(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var domainName string
	var status string
	var description string
	result := &cobra.Command{
		Use:   "update-address [identifier]",
		Short: "Change an IP address's DNS name, status or description; an empty value clears",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			identifier, e := strconv.Atoi(arguments[0])
			errors.PanicOnError(e)
			given := o.Flags().Changed
			body := client.UpdateAddressRequest{}

			if given("dns-name") {
				body.DomainName = &domainName
			}

			if given("status") {
				body.Status = &status
			}

			if given("description") {
				body.Description = &description
			}

			t.EmitValue(
				c.UpdateAddress(context.Background(), int64(identifier), body),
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
		&status,
		"status",
		"",
		"active, reserved, deprecated, dhcp or slaac",
	)
	result.Flags().StringVar(&description, "description", "", "description")

	return result
}
