package document_collector

import "github.com/prometheus/client_golang/prometheus"

type Collector struct {
	counts func() map[string]int
	count  *prometheus.Desc
}
