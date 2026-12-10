package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/node_status"
	"github.com/luthermonson/go-proxmox"
)

type NodeClient interface {
	Nodes(x context.Context) (proxmox.NodeStatuses, error)
	Node(
		x context.Context,
		name string,
	) (*proxmox.Node, error)
	NodeStatus(
		x context.Context,
		name string,
	) (*node_status.Status, error)
	NodeVersion(
		x context.Context,
		n *proxmox.Node,
	) (*proxmox.Version, error)
	ClusterResources(
		x context.Context,
		filters ...string,
	) (proxmox.ClusterResources, error)
	GuestsNotInBackup(x context.Context) ([]*proxmox.BackupGuestEntry, error)
	UpdatesPending(
		x context.Context,
		n *proxmox.Node,
	) ([]*proxmox.APTUpdate, error)
	Networks(
		x context.Context,
		n *proxmox.Node,
	) (proxmox.NodeNetworks, error)
	Storages(
		x context.Context,
		n *proxmox.Node,
	) (proxmox.Storages, error)
	Storage(
		x context.Context,
		n *proxmox.Node,
		name string,
	) (*proxmox.Storage, error)
	StorageContent(
		x context.Context,
		s *proxmox.Storage,
	) ([]*proxmox.StorageContent, error)
	DownloadLocator(
		x context.Context,
		s *proxmox.Storage,
		content string,
		filename string,
		l string,
	) (*proxmox.Task, error)
	MustNodes(x context.Context) proxmox.NodeStatuses
	MustNode(
		x context.Context,
		name string,
	) *proxmox.Node
}
