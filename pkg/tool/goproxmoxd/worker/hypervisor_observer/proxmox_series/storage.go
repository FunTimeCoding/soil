package proxmox_series

import "github.com/prometheus/client_golang/prometheus"

type Storage struct {
	Status *prometheus.Desc
	Used   *prometheus.Desc
	Total  *prometheus.Desc
	Shared *prometheus.Desc
}
