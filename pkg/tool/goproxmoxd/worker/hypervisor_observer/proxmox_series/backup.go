package proxmox_series

import "github.com/prometheus/client_golang/prometheus"

type Backup struct {
	Missing      *prometheus.Desc
	MissingCount *prometheus.Desc
}
