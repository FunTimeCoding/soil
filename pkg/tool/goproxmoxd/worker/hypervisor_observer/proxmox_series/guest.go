package proxmox_series

import "github.com/prometheus/client_golang/prometheus"

type Guest struct {
	Status          *prometheus.Desc
	Template        *prometheus.Desc
	Tag             *prometheus.Desc
	Processor       *prometheus.Desc
	ProcessorCount  *prometheus.Desc
	MemoryUsed      *prometheus.Desc
	MemoryTotal     *prometheus.Desc
	DiskUsed        *prometheus.Desc
	DiskTotal       *prometheus.Desc
	Uptime          *prometheus.Desc
	NetworkReceive  *prometheus.Desc
	NetworkTransmit *prometheus.Desc
	DiskRead        *prometheus.Desc
	DiskWritten     *prometheus.Desc
}
