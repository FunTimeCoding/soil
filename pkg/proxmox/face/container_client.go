package face

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

type ContainerClient interface {
	Containers(
		x context.Context,
		n *proxmox.Node,
	) (proxmox.Containers, error)
	Container(
		x context.Context,
		n *proxmox.Node,
		identifier int,
	) (*proxmox.Container, error)
	StartContainer(
		x context.Context,
		v *proxmox.Container,
	) (*proxmox.Task, error)
	StopContainer(
		x context.Context,
		v *proxmox.Container,
	) (*proxmox.Task, error)
	ShutdownContainer(
		x context.Context,
		v *proxmox.Container,
	) (*proxmox.Task, error)
	MustContainers(
		x context.Context,
		n *proxmox.Node,
	) proxmox.Containers
	MustContainer(
		x context.Context,
		n *proxmox.Node,
		identifier int,
	) *proxmox.Container
}
