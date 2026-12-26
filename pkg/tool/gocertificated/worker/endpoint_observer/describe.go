package endpoint_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(c chan<- *prometheus.Desc) {
	c <- o.expiry
	c <- o.verified
	c <- o.answered
}
