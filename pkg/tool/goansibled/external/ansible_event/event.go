package ansible_event

import "time"

type Event struct {
	Kind      string              `json:"_event"`
	Timestamp time.Time           `json:"_timestamp"`
	Play      *Unit               `json:"play"`
	Task      *Unit               `json:"task"`
	Hosts     map[string]*Outcome `json:"hosts"`
	Stats     map[string]*Stat    `json:"stats"`
}
