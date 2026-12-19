package hypervisor_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(d chan<- *prometheus.Desc) {
	n, g, s := o.node, o.guest, o.storage

	for _, v := range []*prometheus.Desc{
		n.Status, n.Processor, n.ProcessorCount, n.MemoryUsed, n.MemoryTotal,
		n.DiskUsed, n.DiskTotal, n.Uptime, n.Version, n.UpdatePending,
		g.Status, g.Template, g.Tag, g.Processor, g.ProcessorCount,
		g.MemoryUsed, g.MemoryTotal, g.DiskUsed, g.DiskTotal, g.Uptime,
		g.NetworkReceive, g.NetworkTransmit, g.DiskRead, g.DiskWritten,
		s.Status, s.Used, s.Total, s.Shared,
		o.backup.Missing, o.backup.MissingCount,
		o.scrape.Success, o.scrape.Duration,
	} {
		d <- v
	}
}
