package hypervisor_observer

import (
	"github.com/luthermonson/go-proxmox"
	"github.com/prometheus/client_golang/prometheus"
)

func (o *Observer) collectVersion(
	m chan<- prometheus.Metric,
	hypervisor string,
	node string,
	v *proxmox.Version,
) {
	m <- gauge(
		o.node.Version,
		1,
		hypervisor,
		node,
		v.Release,
		v.RepoID,
		v.Version,
	)
}
