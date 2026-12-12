package load_failure

import "time"

type LoadFailureError struct {
	Package string
	Cause   error
	Touched time.Time
}
