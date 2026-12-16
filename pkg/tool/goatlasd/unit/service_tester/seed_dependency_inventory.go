package service_tester

import "github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"

func (t *Tester) SeedDependencyInventory() {
	active := "active"
	offline := "offline"
	delta := "198.51.100.8/24"
	foxtrot := "198.51.100.9/24"
	golf := "198.51.100.10/24"
	golfName := "golf"
	t.Netbox.DeviceList = []*client.Device{
		{Identifier: 41, Name: "delta", PrimaryAddress: &delta, Status: &active},
		{
			Identifier:     42,
			Name:           "foxtrot",
			PrimaryAddress: &foxtrot,
			Status:         &offline,
		},
		{Identifier: 43, Name: "golf", PrimaryAddress: &golf, Status: &active},
	}
	t.Netbox.AddressList = []*client.Address{
		{Address: "198.51.100.10", Device: &golfName},
		{Address: "203.0.113.7", Device: &golfName},
	}
}
