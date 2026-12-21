package ansible_event

import "time"

type Span struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}
