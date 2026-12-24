package outage_edge

import "time"

func End(
	host string,
	duration time.Duration,
) *Edge {
	return &Edge{Host: host, Duration: duration}
}
