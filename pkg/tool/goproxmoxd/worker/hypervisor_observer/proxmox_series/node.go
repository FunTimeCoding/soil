package proxmox_series

import "github.com/prometheus/client_golang/prometheus"

type Node struct {
	Status         *prometheus.Desc
	Processor      *prometheus.Desc
	ProcessorCount *prometheus.Desc
	MemoryUsed     *prometheus.Desc
	MemoryTotal    *prometheus.Desc
	DiskUsed       *prometheus.Desc
	DiskTotal      *prometheus.Desc
	Uptime         *prometheus.Desc
	Version        *prometheus.Desc
	UpdatePending  *prometheus.Desc
}
