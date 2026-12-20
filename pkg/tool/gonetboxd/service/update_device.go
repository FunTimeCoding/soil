package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/device_change"
)

func (s *Service) UpdateDevice(
	x context.Context,
	name string,
	c *device_change.Change,
) (*device.Device, error) {
	return peer.GuardedWrite(
		x,
		s.guard,
		func(y context.Context) (*device.Device, error) {
			if c.PrimaryAddress != nil {
				if _, e := s.client.SetDevicePrimaryAddress(
					y,
					name,
					*c.PrimaryAddress,
				); e != nil {
					return nil, e
				}
			}

			if c.ManagementAddress != nil {
				if _, e := s.client.SetDeviceManagementAddress(
					y,
					name,
					*c.ManagementAddress,
				); e != nil {
					return nil, e
				}
			}

			if c.Location != nil {
				if _, e := s.client.SetDeviceLocation(
					y,
					name,
					*c.Location,
				); e != nil {
					return nil, e
				}
			}

			if c.Platform != nil {
				if _, e := s.client.SetDevicePlatform(
					y,
					name,
					*c.Platform,
				); e != nil {
					return nil, e
				}
			}

			if c.Type != nil {
				if _, e := s.client.SetDeviceType(y, name, *c.Type); e != nil {
					return nil, e
				}
			}

			if c.Role != nil {
				if _, e := s.client.SetDeviceRole(y, name, *c.Role); e != nil {
					return nil, e
				}
			}

			if c.Site != nil {
				if _, e := s.client.SetDeviceSite(y, name, *c.Site); e != nil {
					return nil, e
				}
			}

			if c.Tenant != nil {
				if _, e := s.client.SetDeviceTenant(y, name, *c.Tenant); e != nil {
					return nil, e
				}
			}

			if c.Status != nil {
				if _, e := s.client.SetDeviceStatus(y, name, *c.Status); e != nil {
					return nil, e
				}
			}

			if c.Serial != nil {
				if _, e := s.client.SetDeviceSerial(y, name, *c.Serial); e != nil {
					return nil, e
				}
			}

			if c.Description != nil {
				if _, e := s.client.SetDeviceDescription(
					y,
					name,
					*c.Description,
				); e != nil {
					return nil, e
				}
			}

			if c.CustomFields != nil {
				if _, e := s.client.SetDeviceCustomFields(
					y,
					name,
					c.CustomFields,
				); e != nil {
					return nil, e
				}
			}

			if c.LocalContext != nil {
				if _, e := s.client.SetDeviceLocalContext(
					y,
					name,
					*c.LocalContext,
				); e != nil {
					return nil, e
				}
			}

			if c.Name != nil {
				renamed, e := s.client.RenameDevice(y, name, *c.Name)

				if e != nil {
					return nil, e
				}

				name = renamed.Name
			}

			return s.client.Device(y, name)
		},
	)
}
