package mock_client

import (
	"github.com/funtimecoding/soil/pkg/proxmox/node_status"
	"github.com/luthermonson/go-proxmox"
	"testing"
)

func New(t *testing.T) *Client {
	t.Helper()
	result := &Client{
		nodes:              make(map[string]*proxmox.Node),
		nodeStatuses:       make(map[string]*node_status.Status),
		machines:           make(map[string]map[int]*proxmox.VirtualMachine),
		containers:         make(map[string]map[int]*proxmox.Container),
		machineSnapshots:   make(map[int][]*proxmox.VirtualMachineSnapshot),
		containerSnapshots: make(map[int][]*proxmox.ContainerSnapshot),
		networks:           make(map[string]proxmox.NodeNetworks),
		storages:           make(map[string]proxmox.Storages),
		storageContent:     make(map[string][]*proxmox.StorageContent),
		updatesPending:     make(map[string][]*proxmox.APTUpdate),
		version:            &proxmox.Version{},
		nextIdentifier:     100,
	}
	t.Cleanup(result.Close)

	return result
}
