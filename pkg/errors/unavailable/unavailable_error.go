package unavailable

import "time"

type UnavailableError struct {
	Message   string
	StartTime time.Time
	Reason    string
}
