package gonetbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/spf13/cobra"
)

func updateDevice(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var name string
	var primaryAddress string
	var outOfBandAddress string
	var location string
	var platform string
	var deviceType string
	var role string
	var site string
	var tenant string
	var status string
	var serial string
	var description string
	var customFields func() *map[string]any
	var localContext func() *map[string]any
	result := &cobra.Command{
		Use:   "update-device [device]",
		Short: "Update device fields",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			body := client.UpdateDeviceRequest{}

			if name != "" {
				body.Name = &name
			}

			if primaryAddress != "" {
				body.PrimaryAddress = &primaryAddress
			}

			if outOfBandAddress != "" {
				body.OutOfBandAddress = &outOfBandAddress
			}

			if location != "" {
				body.Location = &location
			}

			if platform != "" {
				body.Platform = &platform
			}

			if deviceType != "" {
				body.Type = &deviceType
			}

			if role != "" {
				body.Role = &role
			}

			if site != "" {
				body.Site = &site
			}

			if tenant != "" {
				body.Tenant = &tenant
			}

			if status != "" {
				body.Status = &status
			}

			if serial != "" {
				body.Serial = &serial
			}

			if description != "" {
				body.Description = &description
			}

			body.CustomFields = customFields()
			body.LocalContext = localContext()
			t.EmitValue(
				c.UpdateDevice(context.Background(), arguments[0], body),
			)
		},
	}
	customFields = customFieldFlag(result)
	localContext = localContextFlag(result)
	result.Flags().StringVar(&name, "name", "", "new device name")
	result.Flags().StringVar(
		&outOfBandAddress,
		"out-of-band-address",
		"",
		"address its out-of-band controller (AMT, IPMI) answers on, to set as out-of-band (must be assigned to the device)",
	)
	result.Flags().StringVar(
		&primaryAddress,
		"primary-address",
		"",
		"address to set as primary (must be assigned to the device)",
	)
	result.Flags().StringVar(
		&location,
		"location",
		"",
		"location name to assign (must already exist)",
	)
	result.Flags().StringVar(
		&platform,
		"platform",
		"",
		"platform name to assign (must already exist)",
	)
	result.Flags().StringVar(
		&deviceType,
		"type",
		"",
		"device type model to assign (must already exist); components stay as they are",
	)
	result.Flags().StringVar(
		&role,
		"role",
		"",
		"device role name to assign (must already exist)",
	)
	result.Flags().StringVar(
		&site,
		"site",
		"",
		"site name to assign (must already exist)",
	)
	result.Flags().StringVar(
		&tenant,
		"tenant",
		"",
		"tenant name to assign (must already exist)",
	)
	result.Flags().StringVar(
		&status,
		"status",
		"",
		"status (active, offline, planned, staged, failed, inventory, decommissioning)",
	)
	result.Flags().StringVar(&serial, "serial", "", "serial number")
	result.Flags().StringVar(
		&description,
		"description",
		"",
		"device description",
	)

	return result
}
