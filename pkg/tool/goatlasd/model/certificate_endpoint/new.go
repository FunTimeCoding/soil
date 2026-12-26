package certificate_endpoint

import "time"

func New(
	source string,
	target string,
	port int,
	observeTime time.Time,
) *Endpoint {
	return &Endpoint{
		Source:      source,
		Target:      target,
		Port:        port,
		ObserveTime: observeTime,
	}
}
