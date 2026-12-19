package proxmox_series

import "github.com/prometheus/client_golang/prometheus"

func description(
	name string,
	help string,
	labels []string,
) *prometheus.Desc {
	return prometheus.NewDesc(name, help, labels, nil)
}
