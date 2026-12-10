package face

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

type MachineClient interface {
	Machines(
		x context.Context,
		n *proxmox.Node,
	) (proxmox.VirtualMachines, error)
	Machine(
		x context.Context,
		n *proxmox.Node,
		identifier int,
	) (*proxmox.VirtualMachine, error)
	CreateMachine(
		x context.Context,
		n *proxmox.Node,
		identifier int,
		options ...proxmox.VirtualMachineOption,
	) (*proxmox.Task, error)
	CloneMachine(
		x context.Context,
		vm *proxmox.VirtualMachine,
		options *proxmox.VirtualMachineCloneOptions,
	) (int, *proxmox.Task, error)
	DeleteMachine(
		x context.Context,
		v *proxmox.VirtualMachine,
		options *proxmox.VirtualMachineDeleteOptions,
	) (*proxmox.Task, error)
	StartMachine(
		x context.Context,
		v *proxmox.VirtualMachine,
	) (*proxmox.Task, error)
	StopMachine(
		x context.Context,
		v *proxmox.VirtualMachine,
	) (*proxmox.Task, error)
	ShutdownMachine(
		x context.Context,
		v *proxmox.VirtualMachine,
	) (*proxmox.Task, error)
	ResetMachine(
		x context.Context,
		v *proxmox.VirtualMachine,
	) (*proxmox.Task, error)
	ResizeDisk(
		x context.Context,
		v *proxmox.VirtualMachine,
		disk string,
		size string,
	) (*proxmox.Task, error)
	UpdateMachineConfiguration(
		x context.Context,
		v *proxmox.VirtualMachine,
		options ...proxmox.VirtualMachineOption,
	) error
	NextIdentifier(x context.Context) (int, error)
	AwaitTask(
		x context.Context,
		t *proxmox.Task,
		seconds int,
	) error
	MustMachines(
		x context.Context,
		n *proxmox.Node,
	) proxmox.VirtualMachines
	MustMachine(
		x context.Context,
		n *proxmox.Node,
		identifier int,
	) *proxmox.VirtualMachine
}
