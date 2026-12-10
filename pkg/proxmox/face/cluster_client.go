package face

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

type ClusterClient interface {
	Cluster(x context.Context) (*proxmox.Cluster, error)
	Version(x context.Context) (*proxmox.Version, error)
	MustCluster(x context.Context) *proxmox.Cluster
	MustVersion(x context.Context) *proxmox.Version
}
