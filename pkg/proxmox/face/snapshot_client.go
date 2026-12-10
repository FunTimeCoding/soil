package face

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

type SnapshotClient interface {
	MachineSnapshots(
		x context.Context,
		v *proxmox.VirtualMachine,
	) ([]*proxmox.VirtualMachineSnapshot, error)
	CreateMachineSnapshot(
		x context.Context,
		v *proxmox.VirtualMachine,
		name string,
	) (*proxmox.Task, error)
	DeleteMachineSnapshot(
		x context.Context,
		v *proxmox.VirtualMachine,
		name string,
	) (*proxmox.Task, error)
	RollbackMachineSnapshot(
		x context.Context,
		v *proxmox.VirtualMachine,
		name string,
	) (*proxmox.Task, error)
	ContainerSnapshots(
		x context.Context,
		v *proxmox.Container,
	) ([]*proxmox.ContainerSnapshot, error)
	CreateContainerSnapshot(
		x context.Context,
		v *proxmox.Container,
		name string,
	) (*proxmox.Task, error)
	DeleteContainerSnapshot(
		x context.Context,
		v *proxmox.Container,
		name string,
	) (*proxmox.Task, error)
	RollbackContainerSnapshot(
		x context.Context,
		v *proxmox.Container,
		name string,
	) (*proxmox.Task, error)
}
