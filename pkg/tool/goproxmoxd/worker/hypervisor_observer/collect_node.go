package hypervisor_observer

import (
	"github.com/luthermonson/go-proxmox"
	"github.com/prometheus/client_golang/prometheus"
)

func (o *Observer) collectNode(
	m chan<- prometheus.Metric,
	hypervisor string,
	r *proxmox.ClusterResource,
) {
	n := o.node
	label := []string{hypervisor, r.Node}
	m <- gauge(n.Status, 1, hypervisor, r.Node, r.Status)
	m <- gauge(n.Processor, r.CPU, label...)
	m <- gauge(n.ProcessorCount, float64(r.MaxCPU), label...)
	m <- gauge(n.MemoryUsed, float64(r.Mem), label...)
	m <- gauge(n.MemoryTotal, float64(r.MaxMem), label...)
	m <- gauge(n.DiskUsed, float64(r.Disk), label...)
	m <- gauge(n.DiskTotal, float64(r.MaxDisk), label...)
	m <- gauge(n.Uptime, float64(r.Uptime), label...)
}
