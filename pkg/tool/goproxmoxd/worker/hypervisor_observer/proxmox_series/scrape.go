package proxmox_series

import "github.com/prometheus/client_golang/prometheus"

type Scrape struct {
	Success  *prometheus.Desc
	Duration *prometheus.Desc
}
