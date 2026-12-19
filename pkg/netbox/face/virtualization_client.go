package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_group"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/interface_list"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_disk"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"net"
)

type VirtualizationClient interface {
	Cluster(
		x context.Context,
		n string,
	) (*cluster.Cluster, error)
	Clusters(x context.Context) ([]*cluster.Cluster, error)
	ClusterType(
		x context.Context,
		n string,
	) (*cluster_type.Type, error)
	ClusterTypes(x context.Context) ([]*cluster_type.Type, error)
	CreateCluster(
		x context.Context,
		name string,
		t *cluster_type.Type,
		s *site.Site,
	) (*cluster.Cluster, error)
	CreateClusterType(
		x context.Context,
		name string,
	) (*cluster_type.Type, error)
	UpdateVirtualInterface(
		x context.Context,
		vm *virtual_machine.Machine,
		name string,
		h net.HardwareAddr,
	) (*netbox.VMInterface, error)
	CreateVirtualAddress(
		x context.Context,
		interfaceIdentifier int64,
		address string,
		status string,
		domainName string,
	) (*internet_address.Address, error)
	CreateVirtualDisk(
		x context.Context,
		machine string,
		name string,
		size int32,
	) (*virtual_disk.Disk, error)
	CreateVirtualInterface(
		x context.Context,
		vm *virtual_machine.Machine,
		name string,
	) (*netbox.VMInterface, error)
	CreateVirtualMachine(
		x context.Context,
		name string,
		cl *cluster.Cluster,
	) (*virtual_machine.Machine, error)
	RenameVirtualMachine(
		x context.Context,
		name string,
		newName string,
	) (*virtual_machine.Machine, error)
	SetVirtualMachineCores(
		x context.Context,
		name string,
		cores float64,
	) (*virtual_machine.Machine, error)
	SetVirtualMachineMemory(
		x context.Context,
		name string,
		megabytes int32,
	) (*virtual_machine.Machine, error)
	SetVirtualMachinePlatform(
		x context.Context,
		name string,
		platformName string,
	) (*virtual_machine.Machine, error)
	SetVirtualMachinePrimaryAddress(
		x context.Context,
		name string,
		address string,
	) (*virtual_machine.Machine, error)
	SetVirtualMachineRole(
		x context.Context,
		name string,
		roleName string,
	) (*virtual_machine.Machine, error)
	SetVirtualMachineStatus(
		x context.Context,
		name string,
		status string,
	) (*virtual_machine.Machine, error)
	SetVirtualMachineTenant(
		x context.Context,
		name string,
		tenantName string,
	) (*virtual_machine.Machine, error)
	VirtualMachineAddresses(
		x context.Context,
		machine string,
	) (internet_address_list.List, error)
	VirtualMachine(
		x context.Context,
		n string,
	) (*virtual_machine.Machine, error)
	VirtualMachineDisks(
		x context.Context,
		m *virtual_machine.Machine,
	) ([]*virtual_disk.Disk, error)
	VirtualMachineInterface(
		x context.Context,
		vm *virtual_machine.Machine,
		name string,
	) (*network.Interface, error)
	VirtualMachineInterfaces(
		x context.Context,
		m *virtual_machine.Machine,
	) (interface_list.List, error)
	VirtualMachines(x context.Context) ([]*virtual_machine.Machine, error)
	AssignPhysicalToVirtualInterface(
		x context.Context,
		p *physical_address.Address,
		identifier int64,
	) (*physical_address.Address, error)
	ClusterGroups(x context.Context) ([]*cluster_group.Group, error)
	MustClusterGroups(x context.Context) []*cluster_group.Group
	MustClusterTypes(x context.Context) []*cluster_type.Type
	MustClusters(x context.Context) []*cluster.Cluster
	MustVirtualMachines(x context.Context) []*virtual_machine.Machine
}
