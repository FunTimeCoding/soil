package hypervisor_observer

import (
	"github.com/luthermonson/go-proxmox"
	"github.com/prometheus/client_golang/prometheus"
	"slices"
)

func (o *Observer) collectStorage(
	m chan<- prometheus.Metric,
	hypervisor string,
	r *proxmox.ClusterResource,
) {
	s := o.storage
	label := []string{
		hypervisor,
		r.Node,
		r.Storage,
		r.PluginType,
		sortedContent(r.Content),
	}
	m <- gauge(s.Status, 1, slices.Concat(label, []string{r.Status})...)
	m <- gauge(s.Used, float64(r.Disk), label...)
	m <- gauge(s.Total, float64(r.MaxDisk), label...)
	m <- gauge(s.Shared, float64(r.Shared), label...)
}
