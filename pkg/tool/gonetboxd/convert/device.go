package convert

import (
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func Device(d *device.Device) *server.Device {
	result := &server.Device{Identifier: d.Identifier, Name: d.Name}

	if d.Role != "" {
		result.Role = &d.Role
	}

	if d.Type != "" {
		result.Type = &d.Type
	}

	if d.Site != "" {
		result.Site = &d.Site
	}

	if d.Tenant != "" {
		result.Tenant = &d.Tenant
	}

	if d.Status != "" {
		result.Status = &d.Status
	}

	if d.Serial != "" {
		result.Serial = &d.Serial
	}

	if d.PrimaryAddress != "" {
		result.PrimaryAddress = &d.PrimaryAddress
	}

	if d.ManagementAddress != "" {
		result.ManagementAddress = &d.ManagementAddress
	}

	if len(d.Tags) > 0 {
		result.Tags = &d.Tags
	}

	if len(d.Configuration) > 0 {
		result.Configuration = &d.Configuration
	}

	if len(d.LocalContext) > 0 {
		result.LocalContext = &d.LocalContext
	}

	if len(d.CustomFields) > 0 {
		result.CustomFields = &d.CustomFields
	}

	if d.Link != "" {
		result.Link = &d.Link
	}

	return result
}
