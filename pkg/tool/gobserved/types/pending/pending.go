package pending

import "time"

type Pending struct {
	Rule     string
	Severity string
	Labels   map[string]string
	Since    time.Time
	Fires    time.Time
}
