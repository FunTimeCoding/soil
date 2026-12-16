package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/ansible_inventory"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) AnsibleInventory(
	x context.Context,
	field string,
	site string,
	tenant string,
) (*ansible_inventory.Inventory, error) {
	tenants := tenantList(tenant)

	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*ansible_inventory.Inventory, error) {
			machines, e := s.client.VirtualMachines(y)

			if e != nil {
				return nil, e
			}

			devices, f := s.client.Devices(y)

			if f != nil {
				return nil, f
			}

			if s.powerIntent {
				machines = activeMachines(machines)
				devices = activeDevices(devices)
			}

			if len(tenants) > 0 {
				machines = tenantMachines(machines, tenants)
				devices = tenantDevices(devices, tenants)
			}

			tunnel, g := s.tunnelAddresses(y, site, machines, devices)

			if g != nil {
				return nil, g
			}

			return ansible_inventory.New(field, tunnel, machines, devices), nil
		},
	)
}
