package hypervisor_observer

import (
	"github.com/luthermonson/go-proxmox"
	"github.com/prometheus/client_golang/prometheus"
	"strconv"
)

func (o *Observer) collectBackup(
	m chan<- prometheus.Metric,
	hypervisor string,
	guests []*proxmox.BackupGuestEntry,
) {
	for _, g := range guests {
		m <- gauge(
			o.backup.Missing,
			1,
			hypervisor,
			g.Type,
			strconv.Itoa(g.VMID),
			g.Name,
		)
	}

	m <- gauge(o.backup.MissingCount, float64(len(guests)), hypervisor)
}
