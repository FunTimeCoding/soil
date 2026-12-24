package outage_edge

import "time"

type Edge struct {
	Host        string
	Unreachable bool
	Reason      string
	Duration    time.Duration
}
