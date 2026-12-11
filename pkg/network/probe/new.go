package probe

import "time"

func New(timeout time.Duration) *Probe {
	return &Probe{timeout: timeout}
}
