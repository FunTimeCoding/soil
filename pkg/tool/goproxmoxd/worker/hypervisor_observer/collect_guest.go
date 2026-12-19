package hypervisor_observer

import (
	"github.com/luthermonson/go-proxmox"
	"github.com/prometheus/client_golang/prometheus"
	"slices"
	"strconv"
	"strings"
)

func (o *Observer) collectGuest(
	m chan<- prometheus.Metric,
	hypervisor string,
	r *proxmox.ClusterResource,
) {
	g := o.guest
	label := []string{
		hypervisor,
		r.Node,
		r.Type,
		strconv.FormatUint(r.VMID, 10),
		r.Name,
	}
	m <- gauge(g.Status, 1, slices.Concat(label, []string{r.Status})...)
	m <- gauge(g.Template, float64(r.Template), label...)
	m <- gauge(g.Processor, r.CPU, label...)
	m <- gauge(g.ProcessorCount, float64(r.MaxCPU), label...)
	m <- gauge(g.MemoryUsed, float64(r.Mem), label...)
	m <- gauge(g.MemoryTotal, float64(r.MaxMem), label...)
	m <- gauge(g.DiskUsed, float64(r.Disk), label...)
	m <- gauge(g.DiskTotal, float64(r.MaxDisk), label...)
	m <- gauge(g.Uptime, float64(r.Uptime), label...)
	m <- gauge(g.NetworkReceive, float64(r.NetIn), label...)
	m <- gauge(g.NetworkTransmit, float64(r.NetOut), label...)
	m <- gauge(g.DiskRead, float64(r.DiskRead), label...)
	m <- gauge(g.DiskWritten, float64(r.DiskWrite), label...)

	for tag := range strings.SplitSeq(r.Tags, ",") {
		if tag == "" {
			continue
		}

		m <- gauge(g.Tag, 1, slices.Concat(label, []string{tag})...)
	}
}
