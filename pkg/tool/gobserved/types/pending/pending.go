package pending

import "time"

type Pending struct {
	Rule      string
	Severity  string
	Labels    map[string]string
	StartTime time.Time
	Fires     time.Time
}
